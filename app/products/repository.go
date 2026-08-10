package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "time"

    "architecture-bricks/app/products/domain"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
    pool *pgxpool.Pool
}

func NewProductRepository(ctx context.Context, databaseURL string) (*ProductRepository, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &ProductRepository{pool: pool}, nil
}

func (r *ProductRepository) Close() {
    r.pool.Close()
}

func (r *ProductRepository) Create(ctx context.Context, product *domain.Product, events ...domain.ProductHistoryRow) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    var approveReason *string
    if product.ApproveReason() != "" {
        reason := string(product.ApproveReason())
        approveReason = &reason
    }

    var idempotencyKey *string
    if product.IdempotencyKey() != "" {
        key := product.IdempotencyKey()
        idempotencyKey = &key
    }

    var rejectionReason *string
    if product.RejectionReason() != "" {
        reason := string(product.RejectionReason())
        rejectionReason = &reason
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO product (id, user_id, name, category, description, price, quantity, status, approve_reason, rejection_reason, idempotency_key, version, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW())
    `, product.ID().String(), product.UserID().String(), product.Name(), product.Category(), product.Description(), product.Price(), product.Quantity(), string(product.Status()), approveReason, rejectionReason, idempotencyKey, product.Version())
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            if product.IdempotencyKey() != "" {
                var exists bool
                if checkErr := r.pool.QueryRow(ctx,
                    `SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)`,
                    product.IdempotencyKey()).Scan(&exists); checkErr == nil && exists {
                    return nil
                }
            }
            return domain.ErrProductAlreadyExists
        }

        return err
    }

    createdAt := time.Now()
    for _, event := range events {
        createdAt = createdAt.Add(time.Millisecond)

        payload, marshalErr := marshalEventPayload(event)
        if marshalErr != nil {
            return marshalErr
        }

        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload, created_at)
            VALUES ($1, $2, $3, $4::jsonb, $5)
        `, event.ID, product.ID().String(), event.Event, string(payload), createdAt)
        if err != nil {
            return err
        }
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func (r *ProductRepository) Get(ctx context.Context, id domain.ProductID) (*domain.Product, error) {
    var productID string
    var userID string
    var name string
    var category string
    var description string
    var price uint64
    var quantity uint64
    var status string
    var approveReason *string
    var rejectionReason *string
    var createdAt string
    var updatedAt string
    var version int

    err := r.pool.QueryRow(ctx, `
        SELECT id::text, user_id::text, name, category, description, price, quantity, status, approve_reason, rejection_reason, created_at::text, updated_at::text, version
        FROM product
        WHERE id = $1
    `, id.String()).Scan(&productID, &userID, &name, &category, &description, &price, &quantity, &status, &approveReason, &rejectionReason, &createdAt, &updatedAt, &version)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, domain.ErrProductNotFound
        }

        return nil, err
    }

    product, err := r.buildProduct(productID, userID, name, category, description, price, quantity, status, approveReason, rejectionReason, version)
    if err != nil {
        return nil, err
    }

    product.SetTimestamps(createdAt, updatedAt)

    return product, nil
}

func (r *ProductRepository) ListPending(ctx context.Context, page uint64, limit uint64) ([]*domain.Product, error) {
    query := `
        SELECT id::text, user_id::text, name, category, description, price, quantity, status, approve_reason, rejection_reason, version
        FROM product
        WHERE status = 'pending'
        ORDER BY created_at`
    args := make([]any, 0, 2)
    if limit > 0 {
        if page < 1 {
            page = 1
        }
        args = append(args, limit)
        query += fmt.Sprintf(" LIMIT $%d", len(args))
        args = append(args, (page-1)*limit)
        query += fmt.Sprintf(" OFFSET $%d", len(args))
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]*domain.Product, 0)
    for rows.Next() {
        var productID string
        var userID string
        var name string
        var category string
        var description string
        var price uint64
        var quantity uint64
        var productStatus string
        var approveReason *string
        var rejectionReason *string
        var version int

        if err := rows.Scan(&productID, &userID, &name, &category, &description, &price, &quantity, &productStatus, &approveReason, &rejectionReason, &version); err != nil {
            return nil, err
        }

        product, err := r.buildProduct(productID, userID, name, category, description, price, quantity, productStatus, approveReason, rejectionReason, version)
        if err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *ProductRepository) ListRejected(ctx context.Context) ([]*domain.Product, error) {
    return r.listByStatus(ctx, string(domain.ProductStatusRejected))
}

func (r *ProductRepository) List(ctx context.Context, params domain.ProductListParams) ([]*domain.Product, error) {
    query := `
        SELECT id::text, user_id::text, name, category, description, price, quantity, status, approve_reason, rejection_reason, version
        FROM product
        WHERE 1=1`
    args := make([]any, 0, 4)
    if params.Status != "" {
        args = append(args, string(params.Status))
        query += fmt.Sprintf(" AND status = $%d", len(args))
    }
    if params.Category != "" {
        args = append(args, params.Category)
        query += fmt.Sprintf(" AND category = $%d", len(args))
    }
    if params.PriceFrom > 0 {
        args = append(args, params.PriceFrom)
        query += fmt.Sprintf(" AND price >= $%d", len(args))
    }
    if params.PriceTo > 0 {
        args = append(args, params.PriceTo)
        query += fmt.Sprintf(" AND price <= $%d", len(args))
    }
    if params.CreatedFrom != "" {
        args = append(args, params.CreatedFrom)
        query += fmt.Sprintf(" AND created_at >= $%d", len(args))
    }
    if params.CreatedTo != "" {
        args = append(args, params.CreatedTo)
        query += fmt.Sprintf(" AND created_at <= $%d", len(args))
    }
    switch params.SortBy {
    case "price":
        order := "ASC"
        if params.SortOrder == "desc" {
            order = "DESC"
        }
        query += " ORDER BY price " + order
    case "created_at":
        order := "ASC"
        if params.SortOrder == "desc" {
            order = "DESC"
        }
        query += " ORDER BY created_at " + order
    default:
        query += " ORDER BY created_at"
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]*domain.Product, 0)
    for rows.Next() {
        var productID string
        var userID string
        var name string
        var category string
        var description string
        var price uint64
        var quantity uint64
        var productStatus string
        var approveReason *string
        var rejectionReason *string
        var version int

        if err := rows.Scan(&productID, &userID, &name, &category, &description, &price, &quantity, &productStatus, &approveReason, &rejectionReason, &version); err != nil {
            return nil, err
        }

        product, err := r.buildProduct(productID, userID, name, category, description, price, quantity, productStatus, approveReason, rejectionReason, version)
        if err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *ProductRepository) SearchByName(ctx context.Context, query string, searchIn string) ([]*domain.Product, error) {
    sql := `
        SELECT id::text, user_id::text, name, category, description, price, quantity, status, approve_reason, rejection_reason, version
        FROM product
        WHERE 1=1`
    if searchIn == "description" {
        sql += ` AND description ILIKE '%' || $1 || '%'`
    } else if searchIn == "all" {
        sql += ` AND (name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')`
    } else {
        sql += ` AND name ILIKE '%' || $1 || '%'`
    }
    sql += " ORDER BY created_at"

    rows, err := r.pool.Query(ctx, sql, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]*domain.Product, 0)
    for rows.Next() {
        var productID string
        var userID string
        var name string
        var category string
        var description string
        var price uint64
        var quantity uint64
        var productStatus string
        var approveReason *string
        var rejectionReason *string
        var version int

        if err := rows.Scan(&productID, &userID, &name, &category, &description, &price, &quantity, &productStatus, &approveReason, &rejectionReason, &version); err != nil {
            return nil, err
        }

        product, err := r.buildProduct(productID, userID, name, category, description, price, quantity, productStatus, approveReason, rejectionReason, version)
        if err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *ProductRepository) ModerationStats(ctx context.Context, dateFrom string, dateTo string) (domain.ModerationStats, error) {
    query := `SELECT
        COUNT(*) FILTER (WHERE event = 'product_created'),
        COUNT(*) FILTER (WHERE event = 'product_approved'),
        COUNT(*) FILTER (WHERE event = 'product_rejected')
        FROM event`
    args := make([]any, 0, 2)
    if dateFrom != "" || dateTo != "" {
        query += " WHERE"
        if dateFrom != "" {
            args = append(args, dateFrom)
            query += fmt.Sprintf(" created_at >= $%d", len(args))
        }
        if dateTo != "" {
            if dateFrom != "" {
                query += " AND"
            }
            args = append(args, dateTo)
            query += fmt.Sprintf(" created_at <= $%d", len(args))
        }
    }

    var stats domain.ModerationStats
    err := r.pool.QueryRow(ctx, query, args...).Scan(&stats.Created, &stats.Approved, &stats.Rejected)
    if err != nil {
        return domain.ModerationStats{}, err
    }

    byModerator, err := r.moderationByModerator(ctx, dateFrom, dateTo)
    if err != nil {
        return domain.ModerationStats{}, err
    }
    stats.ByModerator = byModerator

    return stats, nil
}

func (r *ProductRepository) moderationByModerator(ctx context.Context, dateFrom string, dateTo string) ([]domain.ModeratorStat, error) {
    query := `
        SELECT payload->>'moderator_id' AS moderator_id,
               COUNT(*) FILTER (WHERE event = 'product_approved') AS approved,
               COUNT(*) FILTER (WHERE event = 'product_rejected') AS rejected
        FROM event
        WHERE event IN ('product_approved', 'product_rejected')
          AND payload->>'moderator_id' IS NOT NULL`
    args := make([]any, 0, 2)
    if dateFrom != "" {
        args = append(args, dateFrom)
        query += fmt.Sprintf(" AND created_at >= $%d", len(args))
    }
    if dateTo != "" {
        args = append(args, dateTo)
        query += fmt.Sprintf(" AND created_at <= $%d", len(args))
    }
    query += " GROUP BY payload->>'moderator_id'"

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    stats := make([]domain.ModeratorStat, 0)
    for rows.Next() {
        var stat domain.ModeratorStat
        if err := rows.Scan(&stat.ModeratorID, &stat.TotalApproved, &stat.TotalRejected); err != nil {
            return nil, err
        }
        stats = append(stats, stat)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return stats, nil
}

func (r *ProductRepository) listByStatus(ctx context.Context, status string) ([]*domain.Product, error) {
    rows, err := r.pool.Query(ctx, `
        SELECT id::text, user_id::text, name, category, description, price, quantity, status, approve_reason, rejection_reason, version
        FROM product
        WHERE status = $1
        ORDER BY created_at
    `, status)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]*domain.Product, 0)
    for rows.Next() {
        var productID string
        var userID string
        var name string
        var category string
        var description string
        var price uint64
        var quantity uint64
        var productStatus string
        var approveReason *string
        var rejectionReason *string
        var version int

        if err := rows.Scan(&productID, &userID, &name, &category, &description, &price, &quantity, &productStatus, &approveReason, &rejectionReason, &version); err != nil {
            return nil, err
        }

        product, err := r.buildProduct(productID, userID, name, category, description, price, quantity, productStatus, approveReason, rejectionReason, version)
        if err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *ProductRepository) buildProduct(productID string, userID string, name string, category string, description string, price uint64, quantity uint64, status string, approveReason *string, rejectionReason *string, version int) (*domain.Product, error) {
    productIDVO, err := domain.NewProductID(productID)
    if err != nil {
        return nil, err
    }

    userIDVO, err := domain.NewUserID(userID)
    if err != nil {
        return nil, err
    }

    var approveReasonVal domain.ProductApproveReason
    if approveReason != nil {
        approveReasonVal = domain.ProductApproveReason(*approveReason)
    }

    var rejectionReasonVal domain.ProductRejectionReason
    if rejectionReason != nil {
        rejectionReasonVal = domain.ProductRejectionReason(*rejectionReason)
    }

    return domain.LoadProduct(productIDVO, userIDVO, name, category, description, price, quantity, domain.ProductStatus(status), approveReasonVal, rejectionReasonVal, version), nil
}

func (r *ProductRepository) Update(ctx context.Context, product *domain.Product, events ...domain.ProductHistoryRow) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET name = $1, category = $2, price = $3, quantity = $4, status = $5, approve_reason = $6, rejection_reason = $7, version = version + 1
        WHERE id = $8 AND version = $9
    `, product.Name(), product.Category(), product.Price(), product.Quantity(), string(product.Status()), string(product.ApproveReason()), string(product.RejectionReason()), product.ID().String(), product.Version())
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    createdAt := time.Now()
    for _, event := range events {
        createdAt = createdAt.Add(time.Millisecond)

        payload, marshalErr := marshalEventPayload(event)
        if marshalErr != nil {
            return marshalErr
        }

        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload, created_at)
            VALUES ($1, $2, $3, $4::jsonb, $5)
        `, event.ID, product.ID().String(), event.Event, string(payload), createdAt)
        if err != nil {
            return err
        }
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func (r *ProductRepository) GetHistory(ctx context.Context, id domain.ProductID, eventType string, dateFrom string, dateTo string) ([]domain.ProductHistoryRow, error) {
    query := `
        SELECT id::text, event, payload
        FROM event
        WHERE entry_id = $1`
    args := []any{id.String()}
    if eventType != "" {
        args = append(args, eventType)
        query += fmt.Sprintf(" AND event = $%d", len(args))
    }
    if dateFrom != "" {
        args = append(args, dateFrom)
        query += fmt.Sprintf(" AND created_at >= $%d", len(args))
    }
    if dateTo != "" {
        args = append(args, dateTo)
        query += fmt.Sprintf(" AND created_at <= $%d", len(args))
    }
    query += " ORDER BY created_at"

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    history := make([]domain.ProductHistoryRow, 0)
    for rows.Next() {
        var row domain.ProductHistoryRow
        var payload []byte

        if err := rows.Scan(&row.ID, &row.Event, &payload); err != nil {
            return nil, err
        }

        var payloadData map[string]any
        if err := json.Unmarshal(payload, &payloadData); err != nil {
            return nil, err
        }

        if name, ok := payloadData["name"].(string); ok {
            row.Name = name
        }
        if moderatorID, ok := payloadData["moderator_id"].(string); ok {
            row.ModeratorID = moderatorID
        }
        if approveReason, ok := payloadData["approve_reason"].(string); ok {
            row.ApproveReason = approveReason
        }
        if rejectionReason, ok := payloadData["rejection_reason"].(string); ok {
            row.RejectionReason = rejectionReason
        }
        if reason, ok := payloadData["reason"].(string); ok {
            row.Reason = reason
        }
        if price, ok := payloadData["price"].(float64); ok {
            row.Price = uint64(price)
        }
        if quantity, ok := payloadData["quantity"].(float64); ok {
            row.Quantity = uint64(quantity)
        }

        history = append(history, row)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return history, nil
}

func marshalEventPayload(event domain.ProductHistoryRow) ([]byte, error) {
    payloadMap := map[string]any{"name": event.Name}
    if event.ModeratorID != "" {
        payloadMap["moderator_id"] = event.ModeratorID
    }
    if event.ApproveReason != "" {
        payloadMap["approve_reason"] = event.ApproveReason
    }
    if event.RejectionReason != "" {
        payloadMap["rejection_reason"] = event.RejectionReason
    }
    if event.Reason != "" {
        payloadMap["reason"] = event.Reason
    }
    if event.Price != 0 {
        payloadMap["price"] = event.Price
    }
    if event.Quantity != 0 {
        payloadMap["quantity"] = event.Quantity
    }

    return json.Marshal(payloadMap)
}
