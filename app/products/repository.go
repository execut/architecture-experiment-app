package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "strings"

    "architecture-bricks/contract"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

type eventPayload struct {
    ModeratorID     string
    Name            string
    ApproveReason   contract.ProductApproveReason
    RejectionReason contract.ProductRejectionReason
    Price           uint64
    Quantity        uint64
    Category        string
    Reason          string
}

type productRepository struct {
    pool *pgxpool.Pool
}

func newProductRepository(ctx context.Context, databaseURL string) (*productRepository, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &productRepository{pool: pool}, nil
}

func (r *productRepository) Create(ctx context.Context, product Product, events []Event) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    _, err = tx.Exec(ctx, `
        INSERT INTO product (id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, low_stock_threshold, description, idempotency_key, version, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NULLIF($12, ''), $13, NOW())`,
        product.ID, product.Name, product.UserID, product.Status, product.ApproveReason, product.RejectionReason, product.Category, product.Price, product.Quantity, product.LowStockThreshold, product.Description, product.IdempotencyKey, product.Version)
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            if product.IdempotencyKey != "" {
                var exists bool
                checkErr := r.pool.QueryRow(ctx,
                    `SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)`,
                    product.IdempotencyKey).Scan(&exists)
                if checkErr == nil && exists {
                    return nil
                }
            }

            return contract.ErrProductAlreadyExists
        }

        return err
    }

    if err := insertEvents(ctx, tx, events); err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func insertEvents(ctx context.Context, tx pgx.Tx, events []Event) error {
    for i, event := range events {
        payload, err := json.Marshal(eventPayload{
            ModeratorID:     event.ModeratorID,
            Name:            event.Name,
            ApproveReason:   event.ApproveReason,
            RejectionReason: event.RejectionReason,
            Price:           event.Price,
            Quantity:        event.Quantity,
            Category:        event.Category,
            Reason:          event.Reason,
        })
        if err != nil {
            return err
        }

        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload, created_at)
            VALUES ($1, $2, $3, $4, NOW() + ($5 * interval '1 microsecond'))`,
            event.ID, event.EntryID, event.Event, payload, i)
        if err != nil {
            return err
        }
    }

    return nil
}

func (r *productRepository) Get(ctx context.Context, productID string) (Product, error) {
    var product Product
    var approveReason *string
    var rejectionReason *string
    err := r.pool.QueryRow(ctx, `
        SELECT id, name, user_id, status, approve_reason, rejection_reason,
               category, price, quantity, low_stock_threshold, description, version,
               created_at, updated_at
        FROM product
        WHERE id = $1`,
        productID,
    ).Scan(
        &product.ID,
        &product.Name,
        &product.UserID,
        &product.Status,
        &approveReason,
        &rejectionReason,
        &product.Category,
        &product.Price,
        &product.Quantity,
        &product.LowStockThreshold,
        &product.Description,
        &product.Version,
        &product.CreatedAt,
        &product.UpdatedAt,
    )
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return Product{}, contract.ErrProductNotFound
        }

        return Product{}, err
    }

    if approveReason != nil {
        product.ApproveReason = contract.ProductApproveReason(*approveReason)
    }

    if rejectionReason != nil {
        product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
    }

    return product, nil
}

func (r *productRepository) Update(ctx context.Context, product Product, events []Event) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET name = $2, status = $3, approve_reason = $4, rejection_reason = $5,
            category = $6, price = $7, quantity = $8, low_stock_threshold = $9,
            description = $10, version = version + 1, updated_at = NOW()
        WHERE id = $1 AND version = $11`,
        product.ID, product.Name, product.Status, product.ApproveReason, product.RejectionReason,
        product.Category, product.Price, product.Quantity, product.LowStockThreshold,
        product.Description, product.Version)
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    if err := insertEvents(ctx, tx, events); err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    return nil
}

func (r *productRepository) GetHistory(ctx context.Context, productID string, eventType contract.ProductEvent, dateFrom string, dateTo string) ([]Event, error) {
    query := `
        SELECT id, entry_id, event, payload
        FROM event
        WHERE entry_id = $1`
    args := []any{productID}
    argNum := 2

    if eventType != "" {
        query += fmt.Sprintf(`
        AND event = $%d`, argNum)
        args = append(args, eventType)
        argNum++
    }

    if dateFrom != "" {
        query += fmt.Sprintf(`
        AND created_at >= $%d`, argNum)
        args = append(args, dateFrom)
        argNum++
    }

    if dateTo != "" {
        query += fmt.Sprintf(`
        AND created_at <= $%d`, argNum)
        args = append(args, dateTo)
        argNum++
    }

    query += `
        ORDER BY created_at`

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    events := []Event{}
    for rows.Next() {
        var event Event
        var payload []byte
        if err := rows.Scan(&event.ID, &event.EntryID, &event.Event, &payload); err != nil {
            return nil, err
        }

        var ep eventPayload
        if err := json.Unmarshal(payload, &ep); err != nil {
            return nil, err
        }

        event.ModeratorID = ep.ModeratorID
        event.Name = ep.Name
        event.ApproveReason = ep.ApproveReason
        event.RejectionReason = ep.RejectionReason
        event.Price = ep.Price
        event.Quantity = ep.Quantity
        event.Category = ep.Category
        event.Reason = ep.Reason

        events = append(events, event)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return events, nil
}

func (r *productRepository) ListByStatus(ctx context.Context, status contract.ProductStatus, page uint64, limit uint64) ([]Product, error) {
    query := `
        SELECT id, name, user_id, status, approve_reason, rejection_reason,
               category, price, quantity, low_stock_threshold, description, version
        FROM product
        WHERE status = $1
        ORDER BY created_at`
    args := []any{status}

    if limit > 0 {
        offset := uint64(0)
        if page > 1 {
            offset = (page - 1) * limit
        }

        query += `
        LIMIT $2 OFFSET $3`
        args = append(args, limit, offset)
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return scanProducts(rows)
}

func (r *productRepository) List(ctx context.Context, status contract.ProductStatus, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]Product, error) {
    query := `
        SELECT id, name, user_id, status, approve_reason, rejection_reason,
               category, price, quantity, low_stock_threshold, description, version
        FROM product`
    var conditions []string
    args := []any{}
    argNum := 1

    if status != "" {
        conditions = append(conditions, fmt.Sprintf("status = $%d", argNum))
        args = append(args, status)
        argNum++
    }

    if category != "" {
        conditions = append(conditions, fmt.Sprintf("category = $%d", argNum))
        args = append(args, category)
        argNum++
    }

    if priceFrom > 0 {
        conditions = append(conditions, fmt.Sprintf("price >= $%d", argNum))
        args = append(args, priceFrom)
        argNum++
    }

    if priceTo > 0 {
        conditions = append(conditions, fmt.Sprintf("price <= $%d", argNum))
        args = append(args, priceTo)
        argNum++
    }

    if createdFrom != "" {
        conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argNum))
        args = append(args, createdFrom)
        argNum++
    }

    if createdTo != "" {
        conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argNum))
        args = append(args, createdTo)
        argNum++
    }

    if len(conditions) > 0 {
        query += `
        WHERE ` + strings.Join(conditions, " AND ")
    }

    orderColumn := "created_at"
    if sortBy == "price" {
        orderColumn = "price"
    }
    direction := "ASC"
    if strings.ToLower(sortOrder) == "desc" {
        direction = "DESC"
    }

    query += fmt.Sprintf(`
        ORDER BY %s %s`, orderColumn, direction)

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return scanProducts(rows)
}

func (r *productRepository) Search(ctx context.Context, query string, searchIn string) ([]Product, error) {
    var where string
    switch searchIn {
    case "description":
        where = "description ILIKE '%' || $1 || '%'"
    case "all":
        where = "(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')"
    default:
        where = "name ILIKE '%' || $1 || '%'"
    }

    rows, err := r.pool.Query(ctx, `
        SELECT id, name, user_id, status, approve_reason, rejection_reason,
               category, price, quantity, low_stock_threshold, description, version
        FROM product
        WHERE `+where+`
        ORDER BY created_at`,
        query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return scanProducts(rows)
}

func (r *productRepository) CountEventsByType(ctx context.Context, dateFrom string, dateTo string) (map[contract.ProductEvent]uint64, error) {
    rows, err := r.pool.Query(ctx, `
        SELECT event, COUNT(*)
        FROM event
        WHERE created_at >= $1 AND created_at <= $2
        GROUP BY event`,
        dateFrom, dateTo)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    counts := map[contract.ProductEvent]uint64{}
    for rows.Next() {
        var event contract.ProductEvent
        var count uint64
        if err := rows.Scan(&event, &count); err != nil {
            return nil, err
        }

        counts[event] = count
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return counts, nil
}

func (r *productRepository) ModeratorStats(ctx context.Context, dateFrom string, dateTo string) ([]ModeratorStatData, error) {
    rows, err := r.pool.Query(ctx, `
        SELECT payload->>'ModeratorID', event, COUNT(*)
        FROM event
        WHERE created_at >= $1 AND created_at <= $2
          AND event IN ('product_approved', 'product_rejected')
          AND payload->>'ModeratorID' IS NOT NULL
        GROUP BY payload->>'ModeratorID', event`,
        dateFrom, dateTo)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    agg := map[string]*ModeratorStatData{}
    for rows.Next() {
        var moderatorID string
        var event contract.ProductEvent
        var count uint64
        if err := rows.Scan(&moderatorID, &event, &count); err != nil {
            return nil, err
        }

        if agg[moderatorID] == nil {
            agg[moderatorID] = &ModeratorStatData{ModeratorID: moderatorID}
        }

        if event == contract.EventProductApproved {
            agg[moderatorID].TotalApproved = count
        } else if event == contract.EventProductRejected {
            agg[moderatorID].TotalRejected = count
        }
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    result := make([]ModeratorStatData, 0, len(agg))
    for _, stat := range agg {
        result = append(result, *stat)
    }

    return result, nil
}

func scanProducts(rows pgx.Rows) ([]Product, error) {
    products := []Product{}
    for rows.Next() {
        var product Product
        var approveReason *string
        var rejectionReason *string
        if err := rows.Scan(
            &product.ID,
            &product.Name,
            &product.UserID,
            &product.Status,
            &approveReason,
            &rejectionReason,
            &product.Category,
            &product.Price,
            &product.Quantity,
            &product.LowStockThreshold,
            &product.Description,
            &product.Version,
        ); err != nil {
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
