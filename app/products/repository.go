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

    _, err = tx.Exec(ctx, `INSERT INTO product (id, name, user_id, category, price, quantity, low_stock_threshold, status, approve_reason, version) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
        product.ID, product.Name, product.UserID, product.Category, product.Price, product.Quantity, product.LowStockThreshold, product.Status, product.ApproveReason, product.Version)
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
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
    err := r.pool.QueryRow(ctx, `SELECT id, name, user_id, COALESCE(category, ''), price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE id = $1`, id).
        Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.Version)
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

    commandTag, err := tx.Exec(ctx, `UPDATE product SET name = $1, status = $2, approve_reason = $3, rejection_reason = $4, price = $5, quantity = $6, version = version + 1 WHERE id = $7 AND version = $8`,
        product.Name, product.Status, product.ApproveReason, product.RejectionReason, product.Price, product.Quantity, product.ID, product.Version-1)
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

func (r *Repository) GetHistory(ctx context.Context, productID string) ([]domain.Event, error) {
    rows, err := r.pool.Query(ctx, `SELECT payload FROM event WHERE entry_id = $1 ORDER BY created_at ASC`, productID)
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

func (r *Repository) ListPending(ctx context.Context) ([]domain.Product, error) {
    rows, err := r.pool.Query(ctx, `SELECT id, name, user_id, COALESCE(category, ''), price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '') FROM product WHERE status = $1 ORDER BY id`,
        domain.ProductStatusPending)
    if err != nil {
        return nil, err
    }

    defer rows.Close()

    products := make([]domain.Product, 0)
    for rows.Next() {
        var product domain.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Status, &product.ApproveReason, &product.RejectionReason); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *Repository) ListRejected(ctx context.Context) ([]domain.Product, error) {
    rows, err := r.pool.Query(ctx, `SELECT id, name, user_id, COALESCE(category, ''), price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '') FROM product WHERE status = $1 ORDER BY id`,
        domain.ProductStatusRejected)
    if err != nil {
        return nil, err
    }

    defer rows.Close()

    products := make([]domain.Product, 0)
    for rows.Next() {
        var product domain.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Status, &product.ApproveReason, &product.RejectionReason); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *Repository) ListByStatus(ctx context.Context, status domain.ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder string) ([]domain.Product, error) {
    query := `SELECT id, name, user_id, COALESCE(category, ''), price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '') FROM product`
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
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Status, &product.ApproveReason, &product.RejectionReason); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *Repository) SearchByName(ctx context.Context, query string) ([]domain.Product, error) {
    rows, err := r.pool.Query(ctx, `SELECT id, name, user_id, COALESCE(category, ''), price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '') FROM product WHERE name ILIKE '%' || $1 || '%' ORDER BY id`, query)
    if err != nil {
        return nil, err
    }

    defer rows.Close()

    products := make([]domain.Product, 0)
    for rows.Next() {
        var product domain.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Status, &product.ApproveReason, &product.RejectionReason); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}
