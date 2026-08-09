package products

import (
    "context"
    "errors"
    "fmt"
    "strings"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    pool *pgxpool.Pool
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{pool: pool}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    name := normalizeName(params.Name)
    if name == "" {
        return contract.ErrProductNameRequired
    }

    if len([]rune(name)) > 200 {
        return contract.ErrProductNameTooLong
    }

    if params.RequirePriceQuantity && params.Price == 0 {
        return contract.ErrProductPriceRequired
    }

    if params.RequirePriceQuantity && params.Quantity == 0 {
        return contract.ErrProductQuantityRequired
    }

    if params.IdempotencyKey != "" {
        var exists bool
        err := s.pool.QueryRow(ctx,
            `SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)`,
            params.IdempotencyKey,
        ).Scan(&exists)
        if err != nil {
            return err
        }
        if exists {
            return nil
        }
    }

    status := contract.ProductStatusPending
    approveReason := contract.ProductApproveReason("")
    rejectionReason := contract.ProductRejectionReason("")
    events := []contract.ProductEvent{contract.EventProductCreated}
    if isAutoApprovedName(name) && params.Price <= 5000 {
        status = contract.ProductStatusApproved
        approveReason = contract.ProductApproveReasonAuto
        events = append(events, contract.EventProductAutoApproved)
    } else if isFraudulent(params.Description) {
        status = contract.ProductStatusRejected
        rejectionReason = contract.ProductRejectionReasonAuto
        events = append(events, contract.EventProductRejected)
    }

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    _, err = tx.Exec(ctx,
        `INSERT INTO product (id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, low_stock_threshold, description, idempotency_key) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NULLIF($12, ''))`,
        params.ProductID, name, params.UserID, status, approveReason, rejectionReason, params.Category, params.Price, params.Quantity, params.LowStockThreshold, params.Description, params.IdempotencyKey,
    )
    if err != nil {
        if isUniqueViolation(err) {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    for _, event := range events {
        payload := map[string]any{"name": name}
        if approveReason != "" {
            payload["approve_reason"] = approveReason
        }
        if rejectionReason != "" {
            payload["rejection_reason"] = rejectionReason
        }

        if _, err = tx.Exec(ctx,
            `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
            uuid.NewString(), params.ProductID, event, payload,
        ); err != nil {
            return err
        }
    }

    return tx.Commit(ctx)
}

func isAutoApprovedName(name string) bool {
    return name == "Кот" || name == "Собака"
}

func isFraudulent(text string) bool {
    lower := strings.ToLower(text)

    return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

func exceeds30Percent(oldPrice, newPrice uint64) bool {
    diff := uint64(0)
    if newPrice > oldPrice {
        diff = newPrice - oldPrice
    } else {
        diff = oldPrice - newPrice
    }

    return diff*100 > oldPrice*30
}

func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func isUniqueViolation(err error) bool {
    var pgErr *pgconn.PgError

    return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func scanProducts(rows pgx.Rows) ([]contract.Product, error) {
    products := make([]contract.Product, 0)
    for rows.Next() {
        var product contract.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description); err != nil {
            return nil, err
        }

        products = append(products, product)
    }
    if rows.Err() != nil {
        return nil, rows.Err()
    }

    return products, nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    var currentName string
    var currentDescription string
    var version int

    err = tx.QueryRow(ctx,
        `SELECT name, COALESCE(description, ''), version FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&currentName, &currentDescription, &version)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    newName := normalizeName(params.Name)
    if currentName == newName && params.NewCategory == nil && params.NewPrice == nil && params.NewQuantity == nil && params.NewDescription == nil {
        return contract.ErrProductNameNotChanged
    }

    newDescription := currentDescription
    if params.NewDescription != nil {
        newDescription = *params.NewDescription
    }

    setClauses := []string{"name = $1", "version = version + 1", "updated_at = NOW()",
        "approve_reason = NULL"}
    args := []any{newName}
    if isFraudulent(newDescription) {
        setClauses = append(setClauses, "status = 'rejected'", "rejection_reason = 'Auto'")
    } else {
        setClauses = append(setClauses, "status = 'pending'", "rejection_reason = NULL")
    }
    if params.NewCategory != nil {
        args = append(args, *params.NewCategory)
        setClauses = append(setClauses, fmt.Sprintf("category = $%d", len(args)))
    }
    if params.NewPrice != nil {
        args = append(args, *params.NewPrice)
        setClauses = append(setClauses, fmt.Sprintf("price = $%d", len(args)))
    }
    if params.NewQuantity != nil {
        args = append(args, *params.NewQuantity)
        setClauses = append(setClauses, fmt.Sprintf("quantity = $%d", len(args)))
    }
    if params.NewDescription != nil {
        args = append(args, *params.NewDescription)
        setClauses = append(setClauses, fmt.Sprintf("description = $%d", len(args)))
    }

    args = append(args, params.ProductID, version)
    query := fmt.Sprintf(`UPDATE product SET %s WHERE id = $%d AND version = $%d`,
        strings.Join(setClauses, ", "), len(args)-1, len(args))

    tag, err := tx.Exec(ctx, query, args...)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    if _, err = tx.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), params.ProductID, contract.EventProductUpdated,
        map[string]any{"name": newName},
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    if params.Price > 10_000_000 {
        return contract.ErrProductPriceExceeded
    }

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    var currentPrice uint64
    var status contract.ProductStatus
    err = tx.QueryRow(ctx,
        `SELECT price, status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&currentPrice, &status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    updateQuery := `UPDATE product SET price = $1, updated_at = NOW() WHERE id = $2`
    if currentPrice > 0 && exceeds30Percent(currentPrice, params.Price) {
        updateQuery = `UPDATE product SET price = $1, updated_at = NOW(), status = 'pending', approve_reason = NULL, rejection_reason = NULL WHERE id = $2`
    }

    tag, err := tx.Exec(ctx, updateQuery, params.Price, params.ProductID)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if _, err = tx.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), params.ProductID, contract.EventProductPriceChanged,
        map[string]any{"price": params.Price},
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx,
        `UPDATE product SET quantity = $1, updated_at = NOW() WHERE id = $2`,
        params.Quantity, params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if _, err = tx.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), params.ProductID, contract.EventProductQuantityChanged,
        map[string]any{"quantity": params.Quantity},
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    var name string
    var status contract.ProductStatus
    var userID string
    var rejectionReason string
    err = tx.QueryRow(ctx,
        `SELECT name, status, user_id, COALESCE(rejection_reason, '') FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&name, &status, &userID, &rejectionReason)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if userID == params.ModeratorID {
        return contract.ErrSelfModeration
    }

    if status == contract.ProductStatusRejected && rejectionReason == string(contract.ProductRejectionReasonAuto) {
        return contract.ErrProductCannotBeApproved
    }

    if status == contract.ProductStatusApproved {
        return contract.ErrProductAlreadyApproved
    }

    approveReason := contract.ProductApproveReason(params.Reason)
    if approveReason == "" {
        approveReason = contract.ProductApproveReasonModerator
    }

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = 'approved', approve_reason = $1 WHERE id = $2`,
        approveReason, params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if _, err = tx.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), params.ProductID, contract.EventProductApproved,
        map[string]any{
            "name":           name,
            "moderator_id":   params.ModeratorID,
            "approve_reason": approveReason,
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    var name string
    var status contract.ProductStatus
    err = tx.QueryRow(ctx,
        `SELECT name, status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&name, &status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    rejectionReason := contract.ProductRejectionReason(params.Reason)
    if rejectionReason == "" {
        rejectionReason = contract.ProductRejectionReasonModerator
    }

    var priorRejections int
    err = tx.QueryRow(ctx,
        `SELECT COUNT(*) FROM event WHERE entry_id = $1 AND event = 'product_rejected'`,
        params.ProductID,
    ).Scan(&priorRejections)
    if err != nil {
        return err
    }

    minReasonLen := 10
    tooShortErr := contract.ErrRejectReasonTooShort
    if priorRejections > 0 {
        minReasonLen = 50
        tooShortErr = contract.ErrSecondRejectReasonTooShort
    }

    if params.Reason != "" && len([]rune(params.Reason)) < minReasonLen {
        return tooShortErr
    }

    if status == contract.ProductStatusRejected {
        return contract.ErrProductAlreadyRejected
    }

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = 'rejected', rejection_reason = $1 WHERE id = $2`,
        rejectionReason, params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if _, err = tx.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), params.ProductID, contract.EventProductRejected,
        map[string]any{
            "name":             name,
            "moderator_id":     params.ModeratorID,
            "rejection_reason": rejectionReason,
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    var name string
    var status contract.ProductStatus
    err = tx.QueryRow(ctx,
        `SELECT name, status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&name, &status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    if status == contract.ProductStatusBlocked {
        return contract.ErrProductBlocked
    }

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = 'deleted', deleted_at = NOW() WHERE id = $1`,
        params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if _, err = tx.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), params.ProductID, contract.EventProductDeleted,
        map[string]any{"name": name, "reason": params.Reason},
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    var name string
    err = tx.QueryRow(ctx,
        `SELECT name FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&name)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = 'pending', deleted_at = NULL WHERE id = $1`,
        params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if _, err = tx.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), params.ProductID, contract.EventProductRestored,
        map[string]any{"name": name},
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    var name string
    var status contract.ProductStatus
    err = tx.QueryRow(ctx,
        `SELECT name, status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&name, &status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = 'blocked', blocked_at = NOW() WHERE id = $1`,
        params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if _, err = tx.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), params.ProductID, contract.EventProductBlocked,
        map[string]any{"name": name, "reason": params.Reason},
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    var name string
    err = tx.QueryRow(ctx,
        `SELECT name FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&name)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = 'pending', blocked_at = NULL WHERE id = $1`,
        params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if _, err = tx.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), params.ProductID, contract.EventProductUnblocked,
        map[string]any{"name": name},
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    var product contract.Product

    query := `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), COALESCE(category, ''), price, quantity, low_stock_threshold, COALESCE(description, '') FROM product WHERE id = $1`
    if params.IncludeTimestamps {
        query = `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), COALESCE(category, ''), price, quantity, low_stock_threshold, COALESCE(description, ''), to_char(created_at, 'YYYY-MM-DD HH24:MI:SS'), to_char(COALESCE(updated_at, created_at), 'YYYY-MM-DD HH24:MI:SS') FROM product WHERE id = $1`

        err := s.pool.QueryRow(ctx, query, params.ProductID).Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description, &product.CreatedAt, &product.UpdatedAt)
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, contract.ErrProductNotFound
        }
        if err != nil {
            return contract.Product{}, err
        }

        return product, nil
    }

    err := s.pool.QueryRow(ctx,
        query,
        params.ProductID,
    ).Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.Product{}, contract.ErrProductNotFound
    }
    if err != nil {
        return contract.Product{}, err
    }

    return product, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    query := `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), COALESCE(category, ''), price, quantity, low_stock_threshold, COALESCE(description, '')
         FROM product WHERE status = 'pending' ORDER BY created_at`
    args := make([]any, 0)
    if params.Limit > 0 {
        if params.Page == 0 {
            params.Page = 1
        }
        args = append(args, params.Limit)
        query += fmt.Sprintf(" LIMIT $%d", len(args))
        args = append(args, (params.Page-1)*params.Limit)
        query += fmt.Sprintf(" OFFSET $%d", len(args))
    }

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products, err := scanProducts(rows)
    if err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    rows, err := s.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), COALESCE(category, ''), price, quantity, low_stock_threshold, COALESCE(description, '')
         FROM product WHERE status = 'rejected' ORDER BY created_at`,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products, err := scanProducts(rows)
    if err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    query := `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), COALESCE(category, ''), price, quantity, low_stock_threshold, COALESCE(description, '') FROM product`
    conditions := make([]string, 0)
    args := make([]any, 0)

    if params.Status != "" {
        args = append(args, params.Status)
        conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
    }

    if params.Category != "" {
        args = append(args, params.Category)
        conditions = append(conditions, fmt.Sprintf("category = $%d", len(args)))
    }

    if params.PriceFrom > 0 {
        args = append(args, params.PriceFrom)
        conditions = append(conditions, fmt.Sprintf("price >= $%d", len(args)))
    }

    if params.PriceTo > 0 {
        args = append(args, params.PriceTo)
        conditions = append(conditions, fmt.Sprintf("price <= $%d", len(args)))
    }

    if params.CreatedFrom != "" {
        args = append(args, params.CreatedFrom)
        conditions = append(conditions, fmt.Sprintf("created_at >= $%d::date", len(args)))
    }

    if params.CreatedTo != "" {
        args = append(args, params.CreatedTo)
        conditions = append(conditions, fmt.Sprintf("created_at <= $%d::date", len(args)))
    }

    if len(conditions) > 0 {
        query += " WHERE " + strings.Join(conditions, " AND ")
    }

    sortOrder := "ASC"
    if strings.EqualFold(params.SortOrder, "desc") {
        sortOrder = "DESC"
    }
    orderBy := "created_at"
    if params.SortBy != "" {
        orderBy = params.SortBy
    }
    query += " ORDER BY " + orderBy + " " + sortOrder

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products, err := scanProducts(rows)
    if err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    searchColumn := "name"
    switch params.SearchIn {
    case "description":
        searchColumn = "description"
    case "all":
        searchColumn = "COALESCE(name, '') || ' ' || COALESCE(description, '')"
    }

    query := fmt.Sprintf(`SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), COALESCE(category, ''), price, quantity, low_stock_threshold, COALESCE(description, '')
         FROM product WHERE %s ILIKE '%%' || $1 || '%%' ORDER BY created_at`, searchColumn)

    rows, err := s.pool.Query(ctx, query, params.Query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products, err := scanProducts(rows)
    if err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    query := `SELECT id, event,
                COALESCE(payload->>'name', ''),
                COALESCE(payload->>'approve_reason', ''),
                COALESCE(payload->>'rejection_reason', ''),
                COALESCE(payload->>'moderator_id', ''),
                COALESCE((payload->>'quantity')::bigint, 0),
                COALESCE((payload->>'price')::bigint, 0),
                COALESCE(payload->>'reason', '')
         FROM event WHERE entry_id = $1`
    args := []any{params.ProductID}
    if params.EventType != "" {
        args = append(args, params.EventType)
        query += fmt.Sprintf(" AND event = $%d", len(args))
    }
    if params.DateFrom != "" {
        args = append(args, params.DateFrom)
        query += fmt.Sprintf(" AND created_at >= $%d::date", len(args))
    }
    if params.DateTo != "" {
        args = append(args, params.DateTo)
        query += fmt.Sprintf(" AND created_at <= $%d::date", len(args))
    }
    query += " ORDER BY created_at, ctid"

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    history := make([]contract.ProductHistoryRow, 0)
    for rows.Next() {
        var row contract.ProductHistoryRow
        if err := rows.Scan(&row.ID, &row.Event, &row.Name, &row.ApproveReason, &row.RejectionReason, &row.ModeratorID, &row.Quantity, &row.Price, &row.Reason); err != nil {
            return nil, err
        }

        if row.Event == contract.EventProductQuantityChanged || row.Event == contract.EventProductPriceChanged {
            row.ID = ""
        }

        history = append(history, row)
    }
    if rows.Err() != nil {
        return nil, rows.Err()
    }

    return history, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    stats := contract.ModerationStats{
        PeriodStart: params.DateFrom,
        PeriodEnd:   params.DateTo,
    }

    var created, approved, rejected int
    err := s.pool.QueryRow(ctx,
        `SELECT COUNT(*) FILTER (WHERE event = 'product_created'),
                COUNT(*) FILTER (WHERE event = 'product_approved'),
                COUNT(*) FILTER (WHERE event = 'product_rejected')
         FROM event
         WHERE created_at >= $1::date AND created_at <= $2::date`,
        params.DateFrom, params.DateTo,
    ).Scan(&created, &approved, &rejected)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    stats.TotalCreated = uint64(created)
    stats.TotalApproved = uint64(approved)
    stats.TotalRejected = uint64(rejected)

    rows, err := s.pool.Query(ctx,
        `SELECT COALESCE(payload->>'moderator_id', ''),
                COUNT(*) FILTER (WHERE event = 'product_approved'),
                COUNT(*) FILTER (WHERE event = 'product_rejected')
         FROM event
         WHERE created_at >= $1::date AND created_at <= $2::date
           AND event IN ('product_approved', 'product_rejected')
         GROUP BY payload->>'moderator_id'`,
        params.DateFrom, params.DateTo,
    )
    if err != nil {
        return contract.ModerationStats{}, err
    }
    defer rows.Close()

    stats.ByModerator = make([]contract.ModeratorStat, 0)
    for rows.Next() {
        var stat contract.ModeratorStat
        if err := rows.Scan(&stat.ModeratorID, &stat.TotalApproved, &stat.TotalRejected); err != nil {
            return contract.ModerationStats{}, err
        }

        stats.ByModerator = append(stats.ByModerator, stat)
    }
    if rows.Err() != nil {
        return contract.ModerationStats{}, rows.Err()
    }

    return stats, nil
}
