package products

import (
    "context"
    "encoding/json"
    "errors"
    "strconv"
    "strings"
    "time"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    db *pgxpool.Pool
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{db: pool}, nil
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

    params.Name = normalizeName(params.Name)

    if len([]rune(params.Name)) > 200 {
        return contract.ErrProductNameTooLong
    }

    if params.RequirePriceQuantity {
        if params.Price == 0 {
            return contract.ErrProductPriceRequired
        }
        if params.Quantity == 0 {
            return contract.ErrProductQuantityRequired
        }
    }

    autoApprove := (params.Name == "Кот" || params.Name == "Собака") && params.Price <= 5000
    autoReject := isFraudulent(params.Description)

    status := contract.ProductStatusPending
    approveReason := ""
    rejectionReason := ""
    if autoReject {
        status = contract.ProductStatusRejected
        rejectionReason = string(contract.ProductRejectionReasonAuto)
    } else if autoApprove {
        status = contract.ProductStatusApproved
        approveReason = string(contract.ProductApproveReasonAuto)
    }

    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    createdAt := time.Now()

    tag, err := tx.Exec(ctx,
        `INSERT INTO product (id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, low_stock_threshold, description, updated_at, idempotency_key) VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''), $7, $8, $9, $10, $11, NOW(), NULLIF($12, ''))
         ON CONFLICT DO NOTHING`,
        params.ProductID, params.Name, params.UserID, status, approveReason, rejectionReason, params.Category, params.Price, params.Quantity, params.LowStockThreshold, params.Description, params.IdempotencyKey,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        if params.IdempotencyKey != "" {
            return nil
        }

        return contract.ErrProductAlreadyExists
    }

    if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductCreated, productEventPayload{Name: params.Name}, createdAt); err != nil {
        return err
    }

    if autoReject {
        payload := productEventPayload{Name: params.Name, RejectionReason: string(contract.ProductRejectionReasonAuto)}
        if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductRejected, payload, createdAt.Add(time.Second)); err != nil {
            return err
        }
    } else if autoApprove {
        payload := productEventPayload{Name: params.Name, ApproveReason: string(contract.ProductApproveReasonAuto)}
        if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductAutoApproved, payload, createdAt.Add(time.Second)); err != nil {
            return err
        }
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func (s *Service) writeEvent(ctx context.Context, tx pgx.Tx, productID string, event contract.ProductEvent, payload productEventPayload, createdAt time.Time) error {
    data, err := json.Marshal(payload)
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload, created_at) VALUES ($1, $2, $3, $4, $5)`,
        uuid.NewString(), productID, event, data, createdAt,
    )

    return err
}

type productEventPayload struct {
    Name            string `json:"name"`
    ModeratorID     string `json:"moderator_id,omitempty"`
    ApproveReason   string `json:"approve_reason,omitempty"`
    RejectionReason string `json:"rejection_reason,omitempty"`
    Quantity        uint64 `json:"quantity,omitempty"`
    Price           uint64 `json:"price,omitempty"`
    Reason          string `json:"reason,omitempty"`
}

func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func isFraudulent(description string) bool {
    lowered := strings.ToLower(description)
    return strings.Contains(lowered, "бесплатно") || strings.Contains(lowered, "гарантия 100%")
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    if params.Name == "" {
        return contract.ErrProductNameRequired
    }

    params.Name = normalizeName(params.Name)

    var currentName string
    var version int
    err := s.db.QueryRow(ctx,
        `SELECT name, version FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&currentName, &version)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    hasChanges := false
    sets := make([]string, 0, 5)
    args := make([]any, 0, 5)

    args = append(args, params.Name)
    sets = append(sets, `name = $`+strconv.Itoa(len(args)))
    if params.Name != currentName {
        hasChanges = true
    }

    if params.NewCategory != nil {
        args = append(args, *params.NewCategory)
        sets = append(sets, `category = $`+strconv.Itoa(len(args)))
        hasChanges = true
    }
    if params.NewPrice != nil {
        args = append(args, *params.NewPrice)
        sets = append(sets, `price = $`+strconv.Itoa(len(args)))
        hasChanges = true
    }
    if params.NewQuantity != nil {
        args = append(args, *params.NewQuantity)
        sets = append(sets, `quantity = $`+strconv.Itoa(len(args)))
        hasChanges = true
    }
    if params.NewDescription != nil {
        args = append(args, *params.NewDescription)
        sets = append(sets, `description = $`+strconv.Itoa(len(args)))
        hasChanges = true
    }

    if !hasChanges {
        return contract.ErrProductNameNotChanged
    }

    newDescription := ""
    if params.NewDescription != nil {
        newDescription = *params.NewDescription
    }
    autoReject := isFraudulent(newDescription)

    if autoReject {
        args = append(args, contract.ProductStatusRejected, string(contract.ProductRejectionReasonAuto), params.ProductID, version)
        sets = append(sets, `status = $`+strconv.Itoa(len(args)-3))
        sets = append(sets, `approve_reason = NULL`)
        sets = append(sets, `rejection_reason = $`+strconv.Itoa(len(args)-2))
    } else {
        args = append(args, contract.ProductStatusPending, params.ProductID, version)
        sets = append(sets, `status = $`+strconv.Itoa(len(args)-2))
        sets = append(sets, `approve_reason = NULL`)
        sets = append(sets, `rejection_reason = NULL`)
    }

    query := `UPDATE product SET ` + strings.Join(sets, ", ") + `, version = version + 1 WHERE id = $` + strconv.Itoa(len(args)-1) + ` AND version = $` + strconv.Itoa(len(args))

    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx, query, args...)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductUpdated, productEventPayload{Name: params.Name}, time.Now()); err != nil {
        return err
    }

    if autoReject {
        payload := productEventPayload{Name: params.Name, RejectionReason: string(contract.ProductRejectionReasonAuto)}
        if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductRejected, payload, time.Now()); err != nil {
            return err
        }
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    if params.Price > 10_000_000 {
        return contract.ErrProductPriceExceeded
    }

    var version int
    var name string
    var status contract.ProductStatus
    var currentPrice uint64
    err := s.db.QueryRow(ctx,
        `SELECT version, name, status, price FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&version, &name, &status, &currentPrice)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    newStatus := status
    if currentPrice > 0 {
        delta := float64(params.Price) / float64(currentPrice)
        if delta > 1.3 || delta < 0.7 {
            newStatus = contract.ProductStatusPending
        }
    }

    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx,
        `UPDATE product SET price = $1, status = $2, approve_reason = NULL, rejection_reason = NULL, version = version + 1 WHERE id = $3 AND version = $4`,
        params.Price, newStatus, params.ProductID, version,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    payload := productEventPayload{Price: params.Price}
    if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductPriceChanged, payload, time.Now()); err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    var version int
    var name string
    var status contract.ProductStatus
    err := s.db.QueryRow(ctx,
        `SELECT version, name, status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&version, &name, &status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx,
        `UPDATE product SET quantity = $1, version = version + 1 WHERE id = $2 AND version = $3`,
        params.Quantity, params.ProductID, version,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    payload := productEventPayload{Quantity: params.Quantity}
    if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductQuantityChanged, payload, time.Now()); err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    var version int
    var name string
    var status contract.ProductStatus
    var ownerUserID string
    var rejectionReason *string
    err := s.db.QueryRow(ctx,
        `SELECT version, name, status, user_id, rejection_reason FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&version, &name, &status, &ownerUserID, &rejectionReason)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if ownerUserID == params.ModeratorID {
        return contract.ErrSelfModeration
    }

    if status == contract.ProductStatusApproved {
        return contract.ErrProductAlreadyApproved
    }

    if rejectionReason != nil && *rejectionReason == string(contract.ProductRejectionReasonAuto) {
        return contract.ErrProductCannotBeApproved
    }

    approveReason := string(contract.ProductApproveReasonModerator)
    if params.Reason != "" {
        approveReason = params.Reason
    }

    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = $1, approve_reason = $2, version = version + 1 WHERE id = $3 AND version = $4`,
        contract.ProductStatusApproved, approveReason, params.ProductID, version,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    payload := productEventPayload{
        Name:          name,
        ModeratorID:   params.ModeratorID,
        ApproveReason: approveReason,
    }
    if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductApproved, payload, time.Now()); err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    var version int
    var name string
    var status contract.ProductStatus
    err := s.db.QueryRow(ctx,
        `SELECT version, name, status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&version, &name, &status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status == contract.ProductStatusRejected {
        return contract.ErrProductAlreadyRejected
    }

    rejectionReason := string(contract.ProductRejectionReasonModerator)
    if params.Reason != "" {
        var rejectCount int
        if err := s.db.QueryRow(ctx,
            `SELECT COUNT(*) FROM event WHERE entry_id = $1 AND event = $2`,
            params.ProductID, contract.EventProductRejected,
        ).Scan(&rejectCount); err != nil {
            return err
        }

        minLen := 10
        if rejectCount > 0 {
            minLen = 50
        }
        if len([]rune(params.Reason)) < minLen {
            if minLen == 50 {
                return contract.ErrSecondRejectReasonTooShort
            }
            return contract.ErrRejectReasonTooShort
        }
        rejectionReason = params.Reason
    }

    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = $1, rejection_reason = $2, version = version + 1 WHERE id = $3 AND version = $4`,
        contract.ProductStatusRejected, rejectionReason, params.ProductID, version,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    payload := productEventPayload{
        Name:            name,
        ModeratorID:     params.ModeratorID,
        RejectionReason: rejectionReason,
    }
    if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductRejected, payload, time.Now()); err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    var version int
    var name string
    var status contract.ProductStatus
    err := s.db.QueryRow(ctx,
        `SELECT version, name, status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&version, &name, &status)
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

    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = $1, deleted_at = NOW(), version = version + 1 WHERE id = $2 AND version = $3`,
        contract.ProductStatusDeleted, params.ProductID, version,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductDeleted, productEventPayload{Name: name, Reason: params.Reason}, time.Now()); err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    var version int
    var name string
    var status contract.ProductStatus
    err := s.db.QueryRow(ctx,
        `SELECT version, name, status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&version, &name, &status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status != contract.ProductStatusDeleted {
        return contract.ErrProductNotDeleted
    }

    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = $1, deleted_at = NULL, version = version + 1 WHERE id = $2 AND version = $3`,
        contract.ProductStatusPending, params.ProductID, version,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductRestored, productEventPayload{Name: name}, time.Now()); err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    var version int
    var name string
    var status contract.ProductStatus
    err := s.db.QueryRow(ctx,
        `SELECT version, name, status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&version, &name, &status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = $1, blocked_at = NOW(), version = version + 1 WHERE id = $2 AND version = $3`,
        contract.ProductStatusBlocked, params.ProductID, version,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    payload := productEventPayload{Name: name, ModeratorID: params.ModeratorID, Reason: params.Reason}
    if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductBlocked, payload, time.Now()); err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    var version int
    var name string
    var status contract.ProductStatus
    err := s.db.QueryRow(ctx,
        `SELECT version, name, status FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&version, &name, &status)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if status != contract.ProductStatusBlocked {
        return contract.ErrProductNotBlocked
    }

    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx,
        `UPDATE product SET status = $1, blocked_at = NULL, version = version + 1 WHERE id = $2 AND version = $3`,
        contract.ProductStatusPending, params.ProductID, version,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    payload := productEventPayload{Name: name, ModeratorID: params.ModeratorID}
    if err := s.writeEvent(ctx, tx, params.ProductID, contract.EventProductUnblocked, payload, time.Now()); err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.Product{}, contract.ErrInvalidProductID
    }

    var product contract.Product
    var approveReason *string
    var rejectionReason *string
    if params.IncludeTimestamps {
        var createdAt, updatedAt *time.Time
        err := s.db.QueryRow(ctx,
            `SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description, created_at, updated_at FROM product WHERE id = $1`,
            params.ProductID,
        ).Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &approveReason, &rejectionReason, &product.Category, &product.Price, &product.Quantity, &product.Description, &createdAt, &updatedAt)
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, contract.ErrProductNotFound
        }
        if err != nil {
            return contract.Product{}, err
        }
        if createdAt != nil {
            product.CreatedAt = createdAt.Format(time.RFC3339)
        }
        if updatedAt != nil {
            product.UpdatedAt = updatedAt.Format(time.RFC3339)
        }
    } else {
        err := s.db.QueryRow(ctx,
            `SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description FROM product WHERE id = $1`,
            params.ProductID,
        ).Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &approveReason, &rejectionReason, &product.Category, &product.Price, &product.Quantity, &product.Description)
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, contract.ErrProductNotFound
        }
        if err != nil {
            return contract.Product{}, err
        }
    }
    if approveReason != nil {
        product.ApproveReason = contract.ProductApproveReason(*approveReason)
    }
    if rejectionReason != nil {
        product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
    }

    return product, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    query := `SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price FROM product WHERE status = $1`
    args := []any{contract.ProductStatusPending}

    if params.Limit > 0 {
        args = append(args, params.Limit)
        query += ` LIMIT $` + strconv.Itoa(len(args))
        if params.Page > 1 {
            args = append(args, (params.Page-1)*params.Limit)
            query += ` OFFSET $` + strconv.Itoa(len(args))
        }
    }

    rows, err := s.db.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products, err := s.scanProducts(rows)
    if err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) scanProducts(rows pgx.Rows) ([]contract.Product, error) {
    products := make([]contract.Product, 0)
    for rows.Next() {
        var product contract.Product
        var approveReason *string
        var rejectionReason *string
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &approveReason, &rejectionReason, &product.Category, &product.Price); err != nil {
            return nil, err
        }
        if approveReason != nil {
            product.ApproveReason = contract.ProductApproveReason(*approveReason)
        }
        if rejectionReason != nil {
            product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
        }

        products = append(products, product)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    rows, err := s.db.Query(ctx,
        `SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price FROM product WHERE status = $1`,
        contract.ProductStatusRejected,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products, err := s.scanProducts(rows)
    if err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    query := `SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price FROM product`
    conditions := make([]string, 0)
    args := make([]any, 0)

    if params.Status != "" {
        args = append(args, params.Status)
        conditions = append(conditions, `status = $`+strconv.Itoa(len(args)))
    }
    if params.Category != "" {
        args = append(args, params.Category)
        conditions = append(conditions, `category = $`+strconv.Itoa(len(args)))
    }
    if params.PriceFrom > 0 {
        args = append(args, params.PriceFrom)
        conditions = append(conditions, `price >= $`+strconv.Itoa(len(args)))
    }
    if params.PriceTo > 0 {
        args = append(args, params.PriceTo)
        conditions = append(conditions, `price <= $`+strconv.Itoa(len(args)))
    }
    if params.CreatedFrom != "" {
        args = append(args, params.CreatedFrom)
        conditions = append(conditions, `created_at >= $`+strconv.Itoa(len(args))+"::date")
    }
    if params.CreatedTo != "" {
        args = append(args, params.CreatedTo)
        conditions = append(conditions, `created_at <= $`+strconv.Itoa(len(args))+"::date + INTERVAL '1 day'")
    }

    if len(conditions) > 0 {
        query += ` WHERE ` + strings.Join(conditions, " AND ")
    }

    if params.SortBy == "price" {
        order := "ASC"
        if params.SortOrder == "desc" {
            order = "DESC"
        }
        query += ` ORDER BY price ` + order
    }
    if params.SortBy == "created_at" {
        order := "ASC"
        if params.SortOrder == "desc" {
            order = "DESC"
        }
        query += ` ORDER BY created_at ` + order
    }

    rows, err := s.db.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products, err := s.scanProducts(rows)
    if err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    where := `name ILIKE $1 AND status <> 'deleted'`
    if params.SearchIn == "description" {
        where = `description ILIKE $1 AND status <> 'deleted'`
    } else if params.SearchIn == "all" {
        where = `(name ILIKE $1 OR description ILIKE $1) AND status <> 'deleted'`
    }

    rows, err := s.db.Query(ctx,
        `SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price FROM product WHERE `+where,
        "%"+params.Query+"%",
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products, err := s.scanProducts(rows)
    if err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    query := `SELECT event, payload FROM event WHERE entry_id = $1`
    args := []any{params.ProductID}
    if params.EventType != "" {
        args = append(args, params.EventType)
        query += ` AND event = $` + strconv.Itoa(len(args))
    }
    if params.DateFrom != "" {
        args = append(args, params.DateFrom)
        query += ` AND created_at >= $` + strconv.Itoa(len(args)) + `::date`
    }
    if params.DateTo != "" {
        args = append(args, params.DateTo)
        query += ` AND created_at <= $` + strconv.Itoa(len(args)) + `::date + INTERVAL '1 day'`
    }
    query += ` ORDER BY created_at, id`

    rows, err := s.db.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    history := make([]contract.ProductHistoryRow, 0)
    for rows.Next() {
        var event string
        var payload []byte
        if err := rows.Scan(&event, &payload); err != nil {
            return nil, err
        }

        var eventPayload productEventPayload
        if err := json.Unmarshal(payload, &eventPayload); err != nil {
            return nil, err
        }

        row := contract.ProductHistoryRow{
            Event:           contract.ProductEvent(event),
            Name:            eventPayload.Name,
            ModeratorID:     eventPayload.ModeratorID,
            ApproveReason:   contract.ProductApproveReason(eventPayload.ApproveReason),
            RejectionReason: contract.ProductRejectionReason(eventPayload.RejectionReason),
            Quantity:        eventPayload.Quantity,
            Price:           eventPayload.Price,
            Reason:          eventPayload.Reason,
        }
        if contract.ProductEvent(event) != contract.EventProductQuantityChanged && contract.ProductEvent(event) != contract.EventProductPriceChanged {
            row.ID = params.ProductID
        }

        history = append(history, row)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return history, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    from, to := params.DateFrom, params.DateTo

    rows, err := s.db.Query(ctx,
        `SELECT event, COUNT(*) FROM event
         WHERE event IN ($1, $2, $3)
           AND ($4 = '' OR created_at >= $4::date)
           AND ($5 = '' OR created_at <= $5::date + INTERVAL '1 day')
         GROUP BY event`,
        contract.EventProductCreated, contract.EventProductApproved, contract.EventProductRejected,
        from, to,
    )
    if err != nil {
        return contract.ModerationStats{}, err
    }
    defer rows.Close()

    stats := contract.ModerationStats{
        PeriodStart: from,
        PeriodEnd:   to,
    }
    for rows.Next() {
        var event string
        var count int64
        if err := rows.Scan(&event, &count); err != nil {
            return contract.ModerationStats{}, err
        }

        switch contract.ProductEvent(event) {
        case contract.EventProductCreated:
            stats.TotalCreated = uint64(count)
        case contract.EventProductApproved:
            stats.TotalApproved = uint64(count)
        case contract.EventProductRejected:
            stats.TotalRejected = uint64(count)
        }
    }
    if err := rows.Err(); err != nil {
        return contract.ModerationStats{}, err
    }

    byModeratorRows, err := s.db.Query(ctx,
        `SELECT payload->>'moderator_id' AS moderator_id,
                COUNT(*) FILTER (WHERE event = $1) AS approved,
                COUNT(*) FILTER (WHERE event = $2) AS rejected
         FROM event
         WHERE event IN ($1, $2)
           AND payload->>'moderator_id' <> ''
           AND ($3 = '' OR created_at >= $3::date)
           AND ($4 = '' OR created_at <= $4::date + INTERVAL '1 day')
         GROUP BY payload->>'moderator_id'`,
        contract.EventProductApproved, contract.EventProductRejected, from, to,
    )
    if err != nil {
        return contract.ModerationStats{}, err
    }
    defer byModeratorRows.Close()

    byModerator := make([]contract.ModeratorStat, 0)
    for byModeratorRows.Next() {
        var moderatorID string
        var approved, rejected int64
        if err := byModeratorRows.Scan(&moderatorID, &approved, &rejected); err != nil {
            return contract.ModerationStats{}, err
        }

        byModerator = append(byModerator, contract.ModeratorStat{
            ModeratorID:   moderatorID,
            TotalApproved: uint64(approved),
            TotalRejected: uint64(rejected),
        })
    }
    if err := byModeratorRows.Err(); err != nil {
        return contract.ModerationStats{}, err
    }
    stats.ByModerator = byModerator

    return stats, nil
}
