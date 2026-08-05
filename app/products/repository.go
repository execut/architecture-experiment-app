package products

import (
    "context"
    "encoding/json"
    "errors"
    "strconv"
    "strings"
    "time"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.Repository = (*Repository)(nil)

type Repository struct {
    pool *pgxpool.Pool
}

func NewRepository(ctx context.Context, databaseURL string) (*Repository, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Repository{pool: pool}, nil
}

func (r *Repository) Create(ctx context.Context, product *domain.Product) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }

    defer func() {
        _ = tx.Rollback(ctx)
    }()

    var idempotencyKey any
    if product.IdempotencyKey != "" {
        idempotencyKey = product.IdempotencyKey
    }

    _, err = tx.Exec(ctx, `INSERT INTO product (id, name, user_id, category, price, quantity, low_stock_threshold, description, status, approve_reason, rejection_reason, version, updated_at, idempotency_key) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW(), $13)`,
        product.ID, product.Name, product.UserID, product.Category, product.Price, product.Quantity, product.LowStockThreshold, product.Description, product.Status, product.ApproveReason, product.RejectionReason, product.Version, idempotencyKey)
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            if product.IdempotencyKey != "" {
                return nil
            }

            return domain.ErrProductAlreadyExists
        }

        return err
    }

    base := time.Now()
    for i, event := range product.Events() {
        payload, err := json.Marshal(event)
        if err != nil {
            return err
        }

        createdAt := base.Add(time.Duration(i) * time.Nanosecond)
        _, err = tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload, created_at) VALUES ($1, $2, $3, $4, $5)`,
            uuid.NewString(), product.ID, event.Type, payload, createdAt)
        if err != nil {
            return err
        }
    }

    return tx.Commit(ctx)
}

func (r *Repository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
    var product domain.Product
    err := r.pool.QueryRow(ctx, `SELECT id, name, user_id, COALESCE(category, ''), price, quantity, low_stock_threshold, COALESCE(description, ''), status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), COALESCE(updated_at, created_at), version FROM product WHERE id = $1`, id).
        Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.UpdatedAt, &product.Version)
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, domain.ErrProductNotFound
    }

    if err != nil {
        return nil, err
    }

    return &product, nil
}

func (r *Repository) Update(ctx context.Context, product *domain.Product) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }

    defer func() {
        _ = tx.Rollback(ctx)
    }()

    commandTag, err := tx.Exec(ctx, `UPDATE product SET name = $1, status = $2, approve_reason = $3, rejection_reason = $4, price = $5, quantity = $6, category = $7, description = $8, updated_at = NOW(), version = version + 1 WHERE id = $9 AND version = $10`,
        product.Name, product.Status, product.ApproveReason, product.RejectionReason, product.Price, product.Quantity, product.Category, product.Description, product.ID, product.Version-1)
    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    base := time.Now()
    for i, event := range product.Events() {
        payload, err := json.Marshal(event)
        if err != nil {
            return err
        }

        createdAt := base.Add(time.Duration(i) * time.Nanosecond)
        _, err = tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload, created_at) VALUES ($1, $2, $3, $4, $5)`,
            uuid.NewString(), product.ID, event.Type, payload, createdAt)
        if err != nil {
            return err
        }
    }

    return tx.Commit(ctx)
}

func (r *Repository) GetHistory(ctx context.Context, productID string, eventType domain.EventType, dateFrom, dateTo string) ([]domain.Event, error) {
    query := `SELECT payload FROM event WHERE entry_id = $1`
    args := []any{productID}

    if eventType != "" {
        args = append(args, eventType)
        query += ` AND event = $` + strconv.Itoa(len(args))
    }

    if dateFrom != "" {
        args = append(args, dateFrom)
        query += ` AND created_at >= $` + strconv.Itoa(len(args)) + `::timestamptz`
    }

    if dateTo != "" {
        args = append(args, dateTo)
        query += ` AND created_at <= $` + strconv.Itoa(len(args)) + `::timestamptz`
    }

    query += ` ORDER BY created_at ASC`

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }

    defer rows.Close()

    events := make([]domain.Event, 0)
    for rows.Next() {
        var event domain.Event
        var payload []byte
        if err := rows.Scan(&payload); err != nil {
            return nil, err
        }

        if err := json.Unmarshal(payload, &event); err != nil {
            return nil, err
        }

        events = append(events, event)
    }

    return events, rows.Err()
}

func (r *Repository) ListPending(ctx context.Context, page, limit uint64) ([]domain.Product, error) {
    query := `SELECT id, name, user_id, COALESCE(category, ''), price, quantity, low_stock_threshold, COALESCE(description, ''), status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '') FROM product WHERE status = $1 ORDER BY id`
    args := []any{domain.ProductStatusPending}

    if limit > 0 {
        query += ` LIMIT $2 OFFSET $3`
        args = append(args, limit, (page-1)*limit)
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }

    defer rows.Close()

    products := make([]domain.Product, 0)
    for rows.Next() {
        var product domain.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description, &product.Status, &product.ApproveReason, &product.RejectionReason); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *Repository) ListRejected(ctx context.Context) ([]domain.Product, error) {
    rows, err := r.pool.Query(ctx, `SELECT id, name, user_id, COALESCE(category, ''), price, quantity, low_stock_threshold, COALESCE(description, ''), status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '') FROM product WHERE status = $1 ORDER BY id`,
        domain.ProductStatusRejected)
    if err != nil {
        return nil, err
    }

    defer rows.Close()

    products := make([]domain.Product, 0)
    for rows.Next() {
        var product domain.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description, &product.Status, &product.ApproveReason, &product.RejectionReason); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *Repository) ListByStatus(ctx context.Context, status domain.ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder, createdFrom, createdTo string) ([]domain.Product, error) {
    query := `SELECT id, name, user_id, COALESCE(category, ''), price, quantity, low_stock_threshold, COALESCE(description, ''), status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '') FROM product`
    args := []any{}
    conditions := []string{}

    if status != "" {
        args = append(args, status)
        conditions = append(conditions, `status = $`+strconv.Itoa(len(args)))
    }

    if category != "" {
        args = append(args, category)
        conditions = append(conditions, `category = $`+strconv.Itoa(len(args)))
    }

    if priceFrom > 0 {
        args = append(args, priceFrom)
        conditions = append(conditions, `price >= $`+strconv.Itoa(len(args)))
    }

    if priceTo > 0 {
        args = append(args, priceTo)
        conditions = append(conditions, `price <= $`+strconv.Itoa(len(args)))
    }

    if createdFrom != "" {
        args = append(args, createdFrom)
        conditions = append(conditions, `created_at >= $`+strconv.Itoa(len(args))+`::date`)
    }

    if createdTo != "" {
        args = append(args, createdTo)
        conditions = append(conditions, `created_at <= $`+strconv.Itoa(len(args))+`::date`)
    }

    if len(conditions) > 0 {
        query += ` WHERE ` + strings.Join(conditions, ` AND `)
    }

    if sortBy != "" {
        order := "ASC"
        if strings.EqualFold(sortOrder, "desc") {
            order = "DESC"
        }

        query += ` ORDER BY ` + sortBy + ` ` + order
    } else {
        query += ` ORDER BY id`
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }

    defer rows.Close()

    products := make([]domain.Product, 0)
    for rows.Next() {
        var product domain.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description, &product.Status, &product.ApproveReason, &product.RejectionReason); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *Repository) ModerationStats(ctx context.Context, from, to string) (created, approved, rejected uint64, err error) {
    rows, err := r.pool.Query(ctx, `SELECT event, COUNT(*) FROM event WHERE created_at >= $1::timestamptz AND created_at < $2::timestamptz GROUP BY event`, from, to)
    if err != nil {
        return 0, 0, 0, err
    }

    defer rows.Close()

    for rows.Next() {
        var eventType string
        var count uint64
        if err := rows.Scan(&eventType, &count); err != nil {
            return 0, 0, 0, err
        }

        switch eventType {
        case string(domain.EventProductCreated):
            created += count
        case string(domain.EventProductApproved), string(domain.EventProductAutoApproved):
            approved += count
        case string(domain.EventProductRejected):
            rejected += count
        }
    }

    return created, approved, rejected, rows.Err()
}

func (r *Repository) ModerationStatsByModerator(ctx context.Context, from, to string) ([]domain.ModeratorStat, error) {
    rows, err := r.pool.Query(ctx, `SELECT COALESCE(payload->>'ModeratorID', ''), event, COUNT(*) FROM event WHERE created_at >= $1::timestamptz AND created_at < $2::timestamptz AND event IN ($3, $4) GROUP BY payload->>'ModeratorID', event`, from, to, domain.EventProductApproved, domain.EventProductRejected)
    if err != nil {
        return nil, err
    }

    defer rows.Close()

    statsByModerator := make(map[string]*domain.ModeratorStat)
    for rows.Next() {
        var moderatorID string
        var eventType string
        var count uint64
        if err := rows.Scan(&moderatorID, &eventType, &count); err != nil {
            return nil, err
        }

        stat, ok := statsByModerator[moderatorID]
        if !ok {
            stat = &domain.ModeratorStat{ModeratorID: moderatorID}
            statsByModerator[moderatorID] = stat
        }

        if eventType == string(domain.EventProductApproved) {
            stat.TotalApproved += count
        } else if eventType == string(domain.EventProductRejected) {
            stat.TotalRejected += count
        }
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    stats := make([]domain.ModeratorStat, 0, len(statsByModerator))
    for _, stat := range statsByModerator {
        stats = append(stats, *stat)
    }

    return stats, nil
}

func (r *Repository) SearchByName(ctx context.Context, query, searchIn string) ([]domain.Product, error) {
    condition := `name ILIKE '%' || $1 || '%'`
    switch searchIn {
    case "description":
        condition = `description ILIKE '%' || $1 || '%'`
    case "all":
        condition = `(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')`
    }

    rows, err := r.pool.Query(ctx, `SELECT id, name, user_id, COALESCE(category, ''), price, quantity, low_stock_threshold, COALESCE(description, ''), status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '') FROM product WHERE `+condition+` ORDER BY id`, query)
    if err != nil {
        return nil, err
    }

    defer rows.Close()

    products := make([]domain.Product, 0)
    for rows.Next() {
        var product domain.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description, &product.Status, &product.ApproveReason, &product.RejectionReason); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *Repository) CountPendingByUser(ctx context.Context, userID string) (uint64, error) {
    var count uint64
    err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM product WHERE user_id = $1 AND status = $2`, userID, domain.ProductStatusPending).Scan(&count)
    if err != nil {
        return 0, err
    }

    return count, nil
}
