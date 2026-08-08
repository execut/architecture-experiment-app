package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "math"
    "strings"
    "time"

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

func (s *Service) recordEvent(ctx context.Context, entryID string, event contract.ProductEvent, payload map[string]any) error {
    data, err := json.Marshal(payload)
    if err != nil {
        return err
    }
    _, err = s.pool.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload, created_at)
         VALUES ($1, $2, $3, $4, $5)`,
        uuid.NewString(),
        entryID,
        event,
        data,
        time.Now(),
    )
    return err
}

func (s *Service) normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func (s *Service) isFraudulentDescription(desc string) bool {
    d := strings.ToLower(desc)
    return strings.Contains(d, "бесплатно") || strings.Contains(d, "гарантия 100%")
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    if params.Name == "" {
        return contract.ErrProductNameRequired
    }

    params.Name = s.normalizeName(params.Name)

    if len(params.Name) > 200 {
        return contract.ErrProductNameTooLong
    }

    if params.RequirePriceQuantity {
        if params.Price <= 0 {
            return contract.ErrProductPriceRequired
        }
        if params.Quantity <= 0 {
            return contract.ErrProductQuantityRequired
        }
    }

    if params.IdempotencyKey != "" {
        var keyExists bool
        err := s.pool.QueryRow(ctx,
            "SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)",
            params.IdempotencyKey,
        ).Scan(&keyExists)
        if err != nil {
            return err
        }
        if keyExists {
            return nil
        }
    }

    var exists bool
    err := s.pool.QueryRow(ctx,
        "SELECT EXISTS(SELECT 1 FROM product WHERE id = $1)",
        params.ProductID,
    ).Scan(&exists)
    if err != nil {
        return err
    }
    if exists {
        return contract.ErrProductAlreadyExists
    }

    status := contract.ProductStatusPending
    approveReason := contract.ProductApproveReason("")
    rejectionReason := contract.ProductRejectionReason("")
    autoApprove := (params.Name == "Кот" || params.Name == "Собака") && params.Price <= 5000
    autoReject := s.isFraudulentDescription(params.Description)
    if autoReject {
        status = contract.ProductStatusRejected
        rejectionReason = contract.ProductRejectionReasonAuto
    } else if autoApprove {
        status = contract.ProductStatusApproved
        approveReason = contract.ProductApproveReasonAuto
    }

    var idempotencyKey any
    if params.IdempotencyKey != "" {
        idempotencyKey = params.IdempotencyKey
    }

    _, err = s.pool.Exec(ctx,
        `INSERT INTO product (id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, low_stock_threshold, description, created_at, updated_at, idempotency_key)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
        params.ProductID,
        params.Name,
        params.UserID,
        status,
        approveReason,
        rejectionReason,
        params.Category,
        params.Price,
        params.Quantity,
        params.LowStockThreshold,
        params.Description,
        time.Now(),
        time.Now(),
        idempotencyKey,
    )
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return contract.ErrProductAlreadyExists
        }
        return err
    }

    createdPayload, err := json.Marshal(map[string]any{
        "name": params.Name,
    })
    if err != nil {
        return err
    }
    _, err = s.pool.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload, created_at)
         VALUES ($1, $2, $3, $4, $5)`,
        uuid.NewString(),
        params.ProductID,
        contract.EventProductCreated,
        createdPayload,
        time.Now(),
    )
    if err != nil {
        return err
    }

    if autoApprove {
        autoPayload, err := json.Marshal(map[string]any{
            "name":          params.Name,
            "approve_reason": contract.ProductApproveReasonAuto,
        })
        if err != nil {
            return err
        }
        _, err = s.pool.Exec(ctx,
            `INSERT INTO event (id, entry_id, event, payload, created_at)
             VALUES ($1, $2, $3, $4, $5)`,
            uuid.NewString(),
            params.ProductID,
            contract.EventProductAutoApproved,
            autoPayload,
            time.Now(),
        )
        if err != nil {
            return err
        }
    }

    if autoReject {
        rejectPayload, err := json.Marshal(map[string]any{
            "name":             params.Name,
            "rejection_reason": contract.ProductRejectionReasonAuto,
        })
        if err != nil {
            return err
        }
        _, err = s.pool.Exec(ctx,
            `INSERT INTO event (id, entry_id, event, payload, created_at)
             VALUES ($1, $2, $3, $4, $5)`,
            uuid.NewString(),
            params.ProductID,
            contract.EventProductRejected,
            rejectPayload,
            time.Now(),
        )
        if err != nil {
            return err
        }
    }

    return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    var currentName string
    var version int
    var status contract.ProductStatus
    var currentDescription string

    err := s.pool.QueryRow(ctx,
        `SELECT name, version, status, COALESCE(description, '') FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&currentName, &version, &status, &currentDescription)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    hasOtherChanges := params.NewCategory != nil || params.NewPrice != nil ||
        params.NewQuantity != nil || params.NewDescription != nil

    if params.Name == currentName && !hasOtherChanges {
        return contract.ErrProductNameNotChanged
    }

    params.Name = s.normalizeName(params.Name)
    if params.Name == currentName && !hasOtherChanges {
        return contract.ErrProductNameNotChanged
    }

    newDescription := currentDescription
    if params.NewDescription != nil {
        newDescription = *params.NewDescription
    }
    fraudulent := s.isFraudulentDescription(newDescription)

    tag, err := s.pool.Exec(ctx,
        `UPDATE product
         SET name = $1,
             version = version + 1,
             updated_at = $2,
             status = CASE WHEN $12 THEN $4 WHEN status IN ($3, $4) THEN $5 ELSE status END,
             approve_reason = CASE WHEN $12 THEN '' WHEN status = $3 THEN '' ELSE approve_reason END,
             rejection_reason = CASE WHEN $12 THEN $13 WHEN status = $4 THEN '' ELSE rejection_reason END,
             category = COALESCE($8, category),
             price = COALESCE($9, price),
             quantity = COALESCE($10, quantity),
             description = COALESCE($11, description)
         WHERE id = $6 AND version = $7`,
        params.Name,
        time.Now(),
        contract.ProductStatusApproved,
        contract.ProductStatusRejected,
        contract.ProductStatusPending,
        params.ProductID,
        version,
        params.NewCategory,
        params.NewPrice,
        params.NewQuantity,
        params.NewDescription,
        fraudulent,
        contract.ProductRejectionReasonAuto,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    if err := s.recordEvent(ctx, params.ProductID, contract.EventProductUpdated, map[string]any{
        "name": params.Name,
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    if params.Price > 10_000_000 {
        return contract.ErrProductPriceExceeded
    }

    var currentPrice uint64
    err := s.pool.QueryRow(ctx,
        `SELECT price FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&currentPrice)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    query := `UPDATE product SET price = $1, updated_at = $2 WHERE id = $3`
    args := []any{params.Price, time.Now(), params.ProductID}
    if currentPrice > 0 {
        change := math.Abs(float64(params.Price)-float64(currentPrice)) / float64(currentPrice)
        if change > 0.3 {
            query = `UPDATE product
                     SET price = $1, updated_at = $2, status = $4, approve_reason = '', rejection_reason = ''
                     WHERE id = $3`
            args = append(args, contract.ProductStatusPending)
        }
    }

    tag, err := s.pool.Exec(ctx, query, args...)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if err := s.recordEvent(ctx, params.ProductID, contract.EventProductPriceChanged, map[string]any{
        "price": params.Price,
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    var currentQuantity uint64
    err := s.pool.QueryRow(ctx,
        `SELECT quantity FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&currentQuantity)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    tag, err := s.pool.Exec(ctx,
        `UPDATE product SET quantity = $1, updated_at = $2 WHERE id = $3`,
        params.Quantity,
        time.Now(),
        params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if params.Quantity != currentQuantity {
        if err := s.recordEvent(ctx, params.ProductID, contract.EventProductQuantityChanged, map[string]any{
            "quantity": params.Quantity,
        }); err != nil {
            return err
        }
    }

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    var name string
    var status contract.ProductStatus
    var userID string
    var rejectionReason contract.ProductRejectionReason
    err := s.pool.QueryRow(ctx,
        `SELECT name, status, user_id, COALESCE(rejection_reason, '') FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&name, &status, &userID, &rejectionReason)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if params.ModeratorID == userID {
        return contract.ErrSelfModeration
    }

    if status == contract.ProductStatusRejected && rejectionReason == contract.ProductRejectionReasonAuto {
        return contract.ErrProductCannotBeApproved
    }

    if status == contract.ProductStatusApproved {
        return contract.ErrProductAlreadyApproved
    }

    approveReason := contract.ProductApproveReasonModerator
    if params.Reason != "" {
        approveReason = contract.ProductApproveReason(params.Reason)
    }

    tag, err := s.pool.Exec(ctx,
        `UPDATE product
         SET status = $1, approve_reason = $2, updated_at = $3
         WHERE id = $4`,
        contract.ProductStatusApproved,
        approveReason,
        time.Now(),
        params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if err := s.recordEvent(ctx, params.ProductID, contract.EventProductApproved, map[string]any{
        "name":           name,
        "moderator_id":   params.ModeratorID,
        "approve_reason": approveReason,
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    if params.Reason != "" && len(params.Reason) < 10 {
        return contract.ErrRejectReasonTooShort
    }

    var previousRejections int
    err := s.pool.QueryRow(ctx,
        `SELECT COUNT(*) FROM event WHERE entry_id = $1 AND event = $2`,
        params.ProductID,
        contract.EventProductRejected,
    ).Scan(&previousRejections)
    if err != nil {
        return err
    }
    if previousRejections > 0 && params.Reason != "" && len(params.Reason) < 50 {
        return contract.ErrSecondRejectReasonTooShort
    }

    var name string
    var status contract.ProductStatus
    err = s.pool.QueryRow(ctx,
        `SELECT name, status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&name, &status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status == contract.ProductStatusRejected {
        return contract.ErrProductAlreadyRejected
    }

    rejectionReason := contract.ProductRejectionReasonModerator
    if params.Reason != "" {
        rejectionReason = contract.ProductRejectionReason(params.Reason)
    }

    tag, err := s.pool.Exec(ctx,
        `UPDATE product
         SET status = $1, rejection_reason = $2, updated_at = $3
         WHERE id = $4`,
        contract.ProductStatusRejected,
        rejectionReason,
        time.Now(),
        params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if err := s.recordEvent(ctx, params.ProductID, contract.EventProductRejected, map[string]any{
        "name":             name,
        "moderator_id":     params.ModeratorID,
        "rejection_reason": rejectionReason,
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    var status contract.ProductStatus
    err := s.pool.QueryRow(ctx,
        `SELECT status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&status)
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

    tag, err := s.pool.Exec(ctx,
        `UPDATE product
         SET status = $1, deleted_at = $2, updated_at = $2
         WHERE id = $3`,
        contract.ProductStatusDeleted,
        time.Now(),
        params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if err := s.recordEvent(ctx, params.ProductID, contract.EventProductDeleted, map[string]any{
        "reason": params.Reason,
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    var status contract.ProductStatus
    err := s.pool.QueryRow(ctx,
        `SELECT status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status != contract.ProductStatusDeleted {
        return contract.ErrProductNotDeleted
    }

    tag, err := s.pool.Exec(ctx,
        `UPDATE product
         SET status = $1, deleted_at = NULL, updated_at = $2
         WHERE id = $3`,
        contract.ProductStatusPending,
        time.Now(),
        params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    var status contract.ProductStatus
    err := s.pool.QueryRow(ctx,
        `SELECT status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    tag, err := s.pool.Exec(ctx,
        `UPDATE product
         SET status = $1, blocked_at = $2, updated_at = $2
         WHERE id = $3`,
        contract.ProductStatusBlocked,
        time.Now(),
        params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    if err := s.recordEvent(ctx, params.ProductID, contract.EventProductBlocked, map[string]any{
        "reason": params.Reason,
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    var status contract.ProductStatus
    err := s.pool.QueryRow(ctx,
        `SELECT status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status != contract.ProductStatusBlocked {
        return contract.ErrProductNotBlocked
    }

    tag, err := s.pool.Exec(ctx,
        `UPDATE product
         SET status = $1, blocked_at = NULL, updated_at = $2
         WHERE id = $3`,
        contract.ProductStatusPending,
        time.Now(),
        params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    var product contract.Product

    err := s.pool.QueryRow(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), category, price, quantity, COALESCE(description, ''), COALESCE(created_at::text, ''), COALESCE(updated_at::text, '') FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(
        &product.ID,
        &product.Name,
        &product.UserID,
        &product.Status,
        &product.ApproveReason,
        &product.RejectionReason,
        &product.Category,
        &product.Price,
        &product.Quantity,
        &product.Description,
        &product.CreatedAt,
        &product.UpdatedAt,
    )
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.Product{}, contract.ErrProductNotFound
    }
    if err != nil {
        return contract.Product{}, err
    }

    if !params.IncludeTimestamps {
        product.CreatedAt = ""
        product.UpdatedAt = ""
    }

    return product, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    query := `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '')
              FROM product WHERE status = $1`
    args := []any{contract.ProductStatusPending}
    if params.Limit > 0 {
        query += " LIMIT $2 OFFSET $3"
        args = append(args, params.Limit, (params.Page-1)*params.Limit)
    }

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product
    for rows.Next() {
        var p contract.Product
        if err := rows.Scan(
            &p.ID,
            &p.Name,
            &p.UserID,
            &p.Status,
            &p.ApproveReason,
            &p.RejectionReason,
        ); err != nil {
            return nil, err
        }
        products = append(products, p)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    rows, err := s.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '')
         FROM product WHERE status = $1`,
        contract.ProductStatusRejected,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product
    for rows.Next() {
        var p contract.Product
        if err := rows.Scan(
            &p.ID,
            &p.Name,
            &p.UserID,
            &p.Status,
            &p.ApproveReason,
            &p.RejectionReason,
        ); err != nil {
            return nil, err
        }
        products = append(products, p)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    query := `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), category, price
              FROM product`
    conditions := []string{}
    args := []any{}
    argIdx := 0
    if params.Status != "" {
        argIdx++
        conditions = append(conditions, "status = $"+fmt.Sprint(argIdx))
        args = append(args, params.Status)
    }
    if params.Category != "" {
        argIdx++
        conditions = append(conditions, "category = $"+fmt.Sprint(argIdx))
        args = append(args, params.Category)
    }
    if params.PriceFrom > 0 {
        argIdx++
        conditions = append(conditions, "price >= $"+fmt.Sprint(argIdx))
        args = append(args, params.PriceFrom)
    }
    if params.PriceTo > 0 {
        argIdx++
        conditions = append(conditions, "price <= $"+fmt.Sprint(argIdx))
        args = append(args, params.PriceTo)
    }
    if params.CreatedFrom != "" {
        argIdx++
        conditions = append(conditions, "created_at >= $"+fmt.Sprint(argIdx)+"::date")
        args = append(args, params.CreatedFrom)
    }
    if params.CreatedTo != "" {
        argIdx++
        conditions = append(conditions, "created_at <= $"+fmt.Sprint(argIdx)+"::date")
        args = append(args, params.CreatedTo)
    }
    if len(conditions) > 0 {
        query += " WHERE " + strings.Join(conditions, " AND ")
    }

    if params.SortBy == "price" || params.SortBy == "created_at" {
        order := "ASC"
        if strings.ToLower(params.SortOrder) == "desc" {
            order = "DESC"
        }
        query += " ORDER BY " + params.SortBy + " " + order
    }

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product
    for rows.Next() {
        var p contract.Product
        if err := rows.Scan(
            &p.ID,
            &p.Name,
            &p.UserID,
            &p.Status,
            &p.ApproveReason,
            &p.RejectionReason,
            &p.Category,
            &p.Price,
        ); err != nil {
            return nil, err
        }
        products = append(products, p)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    condition := "name ILIKE $1"
    switch params.SearchIn {
    case "description":
        condition = "description ILIKE $1"
    case "all":
        condition = "(name ILIKE $1 OR description ILIKE $1)"
    }

    rows, err := s.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '')
         FROM product WHERE `+condition,
        "%"+params.Query+"%",
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product
    for rows.Next() {
        var p contract.Product
        if err := rows.Scan(
            &p.ID,
            &p.Name,
            &p.UserID,
            &p.Status,
            &p.ApproveReason,
            &p.RejectionReason,
        ); err != nil {
            return nil, err
        }
        products = append(products, p)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    query := `SELECT id, event, payload FROM event WHERE entry_id = $1`
    args := []any{params.ProductID}
    argIdx := 1
    if params.EventType != "" {
        argIdx++
        query += ` AND event = $` + fmt.Sprint(argIdx)
        args = append(args, params.EventType)
    }
    if params.DateFrom != "" {
        argIdx++
        query += ` AND created_at >= $` + fmt.Sprint(argIdx) + `::date`
        args = append(args, params.DateFrom)
    }
    if params.DateTo != "" {
        argIdx++
        query += ` AND created_at <= $` + fmt.Sprint(argIdx) + `::date`
        args = append(args, params.DateTo)
    }
    query += ` ORDER BY created_at ASC`

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var history []contract.ProductHistoryRow
    for rows.Next() {
        var id string
        var event string
        var payload []byte
        if err := rows.Scan(&id, &event, &payload); err != nil {
            return nil, err
        }

        var p struct {
            Name            string                         `json:"name"`
            ModeratorID     string                         `json:"moderator_id"`
            ApproveReason   contract.ProductApproveReason `json:"approve_reason"`
            RejectionReason contract.ProductRejectionReason `json:"rejection_reason"`
            Quantity        uint64                        `json:"quantity"`
            Price           uint64                        `json:"price"`
            Reason          string                        `json:"reason"`
        }
        _ = json.Unmarshal(payload, &p)

        rowID := id
        if contract.ProductEvent(event) == contract.EventProductQuantityChanged ||
            contract.ProductEvent(event) == contract.EventProductPriceChanged {
            rowID = ""
        }

        history = append(history, contract.ProductHistoryRow{
            ID:              rowID,
            Event:           contract.ProductEvent(event),
            ModeratorID:     p.ModeratorID,
            Name:            p.Name,
            ApproveReason:   p.ApproveReason,
            RejectionReason: p.RejectionReason,
            Quantity:        p.Quantity,
            Price:           p.Price,
            Reason:          p.Reason,
        })
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return history, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    var totalCreated, totalApproved, totalRejected uint64

    err := s.pool.QueryRow(ctx,
        `SELECT
            COUNT(*) FILTER (WHERE created_at >= $1::date AND created_at <= $2::date),
            COUNT(*) FILTER (WHERE status = $3 AND created_at >= $1::date AND created_at <= $2::date),
            COUNT(*) FILTER (WHERE status = $4 AND created_at >= $1::date AND created_at <= $2::date)
         FROM product`,
        params.DateFrom,
        params.DateTo,
        contract.ProductStatusApproved,
        contract.ProductStatusRejected,
    ).Scan(&totalCreated, &totalApproved, &totalRejected)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    rows, err := s.pool.Query(ctx,
        `SELECT payload->>'moderator_id' AS moderator,
                COUNT(*) FILTER (WHERE event = $1),
                COUNT(*) FILTER (WHERE event = $2)
         FROM event
         WHERE created_at >= $3::date AND created_at <= $4::date
           AND event IN ($1, $2)
           AND payload->>'moderator_id' IS NOT NULL
         GROUP BY moderator`,
        contract.EventProductApproved,
        contract.EventProductRejected,
        params.DateFrom,
        params.DateTo,
    )
    if err != nil {
        return contract.ModerationStats{}, err
    }
    defer rows.Close()

    var byModerator []contract.ModeratorStat
    for rows.Next() {
        var m contract.ModeratorStat
        if err := rows.Scan(&m.ModeratorID, &m.TotalApproved, &m.TotalRejected); err != nil {
            return contract.ModerationStats{}, err
        }
        byModerator = append(byModerator, m)
    }
    if err := rows.Err(); err != nil {
        return contract.ModerationStats{}, err
    }

    return contract.ModerationStats{
        PeriodStart:   params.DateFrom,
        PeriodEnd:     params.DateTo,
        TotalCreated:  totalCreated,
        TotalApproved: totalApproved,
        TotalRejected: totalRejected,
        ByModerator:   byModerator,
    }, nil
}
