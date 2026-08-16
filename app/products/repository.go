package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "strings"

    "architecture-bricks/app/products/domain"

    events "architecture-bricks/pkg/optimistic-locking/business-events/domain"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.ProductRepository = (*Repository)(nil)

type Repository struct {
    pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
    return &Repository{pool: pool}
}

func (r *Repository) Save(ctx context.Context, product *domain.Product) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    if product.Exists() {
        result, err := tx.Exec(ctx, `
            UPDATE product SET name = $1, category = $2, description = $3, price = $4, quantity = $5, low_stock_threshold = $6, status = $7, approve_reason = $8, rejection_reason = $9, version = $10, updated_at = NOW()
            WHERE id = $11 AND version = $12`,
            product.Name(), product.Category(), product.Description(), product.Price(), product.Quantity(), product.LowStockThreshold(), string(product.Status()), string(product.ApproveReason()), string(product.RejectionReason()), product.Version(), product.ID(), product.LoadedVersion())
        if err != nil {
            return err
        }

        if result.RowsAffected() == 0 {
            return domain.ErrProductAlreadyChanged
        }
    } else {
        var idempotencyKey interface{}
        if product.IdempotencyKey() != "" {
            idempotencyKey = product.IdempotencyKey()
        }

        _, err = tx.Exec(ctx, `
            INSERT INTO product (id, name, user_id, category, description, price, quantity, low_stock_threshold, status, version, updated_at, idempotency_key)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW(), $11)`,
            product.ID(), product.Name(), product.UserID(), product.Category(), product.Description(), product.Price(), product.Quantity(), product.LowStockThreshold(), string(product.Status()), product.Version(), idempotencyKey)
        if err != nil {
            var pgErr *pgconn.PgError
            if errors.As(err, &pgErr) && pgErr.Code == "23505" {
                return domain.ErrProductAlreadyExists
            }

            return err
        }
    }

    for _, event := range product.EventList() {
        payload, err := json.Marshal(event.Payload())
        if err != nil {
            return err
        }

        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload)
            VALUES ($1, $2, $3, $4)`,
            uuid.NewString(), product.ID(), eventName(event), payload)
        if err != nil {
            return err
        }
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    product.CleanEventList()

    return nil
}

func (r *Repository) Load(ctx context.Context, id string) (*domain.Product, error) {
    product, err := domain.NewProduct(id)
    if err != nil {
        return nil, err
    }

    rows, err := r.pool.Query(ctx, `
        SELECT event, payload
        FROM event
        WHERE entry_id = $1
        ORDER BY created_at ASC`, id)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var version int64
    found := false
    for rows.Next() {
        found = true
        version++

        var eventType string
        var payload []byte
        if err := rows.Scan(&eventType, &payload); err != nil {
            return nil, err
        }

        event, err := domain.EventFromStored(eventType, version, payload)
        if err != nil {
            return nil, err
        }

        product.AddAndApplyEvent(event)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }
    if !found {
        return nil, domain.ErrProductNotFound
    }

    product.CleanEventList()
    product.MarkExists()

    return product, nil
}

func eventName(event events.Event) string {
    switch event.Payload().(type) {
    case domain.EventProductCreated:
        return domain.EventTypeProductCreated
    case domain.EventProductUpdated:
        return domain.EventTypeProductUpdated
    case domain.EventProductApproved:
        return domain.EventTypeProductApproved
    case domain.EventProductRejected:
        return domain.EventTypeProductRejected
    case domain.EventProductAutoApproved:
        return domain.EventTypeProductAutoApproved
    case domain.EventProductDeleted:
        return domain.EventTypeProductDeleted
    case domain.EventProductRestored:
        return domain.EventTypeProductRestored
    case domain.EventProductPriceChanged:
        return domain.EventTypeProductPriceChanged
    case domain.EventProductQuantityChanged:
        return domain.EventTypeProductQuantityChanged
    case domain.EventProductBlocked:
        return domain.EventTypeProductBlocked
    case domain.EventProductUnblocked:
        return domain.EventTypeProductUnblocked
    case domain.EventProductCategoryChanged:
        return domain.EventTypeProductCategoryChanged
    case domain.EventProductDescriptionChanged:
        return domain.EventTypeProductDescriptionChanged
    case domain.EventProductAutoRejected:
        return domain.EventTypeProductAutoRejected
    }

    return ""
}

func (r *Repository) LoadTimestamps(ctx context.Context, id string) (createdAt, updatedAt string, err error) {
    err = r.pool.QueryRow(ctx, `
        SELECT created_at::text, COALESCE(updated_at::text, '')
        FROM product
        WHERE id = $1`, id).Scan(&createdAt, &updatedAt)
    if errors.Is(err, pgx.ErrNoRows) {
        return "", "", domain.ErrProductNotFound
    }
    if err != nil {
        return "", "", err
    }

    return createdAt, updatedAt, nil
}

func (r *Repository) ExistsByKey(ctx context.Context, key string) (bool, error) {
    var exists bool
    err := r.pool.QueryRow(ctx, `
        SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)`, key).Scan(&exists)
    if err != nil {
        return false, err
    }

    return exists, nil
}

func (r *Repository) ListPending(ctx context.Context, page, limit uint64) ([]*domain.Product, error) {
    query := `
        SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, version
        FROM product
        WHERE status = 'pending'
        ORDER BY created_at ASC`
    var args []interface{}

    if limit > 0 {
        args = append(args, limit)
        query += fmt.Sprintf(" LIMIT $%d", len(args))
        if page > 1 {
            args = append(args, (page-1)*limit)
            query += fmt.Sprintf(" OFFSET $%d", len(args))
        }
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]*domain.Product, 0)
    for rows.Next() {
        var id, name, userID, category, description string
        var price, quantity, lowStockThreshold uint64
        var version int64
        if err := rows.Scan(&id, &name, &userID, &category, &description, &price, &quantity, &lowStockThreshold, &version); err != nil {
            return nil, err
        }

        product, err := domain.NewProduct(id)
        if err != nil {
            return nil, err
        }

        product.AddAndApplyEvent(events.NewEvent(version, domain.EventProductCreated{
            UserID:            userID,
            Name:              name,
            Category:          category,
            Description:       description,
            Price:             price,
            Quantity:          quantity,
            LowStockThreshold: lowStockThreshold,
        }))
        product.CleanEventList()
        product.MarkExists()

        products = append(products, product)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *Repository) ListRejected(ctx context.Context) ([]*domain.Product, error) {
    rows, err := r.pool.Query(ctx, `
        SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, version
        FROM product
        WHERE status = 'rejected'
        ORDER BY created_at ASC`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]*domain.Product, 0)
    for rows.Next() {
        var id, name, userID, category, description string
        var price, quantity, lowStockThreshold uint64
        var version int64
        if err := rows.Scan(&id, &name, &userID, &category, &description, &price, &quantity, &lowStockThreshold, &version); err != nil {
            return nil, err
        }

        product, err := domain.NewProduct(id)
        if err != nil {
            return nil, err
        }

        product.AddAndApplyEvent(events.NewEvent(version, domain.EventProductCreated{
            UserID:            userID,
            Name:              name,
            Category:          category,
            Description:       description,
            Price:             price,
            Quantity:          quantity,
            LowStockThreshold: lowStockThreshold,
        }))
        product.AddAndApplyEvent(events.NewEvent(version+1, domain.EventProductRejected{
            Name: name,
        }))
        product.CleanEventList()
        product.MarkExists()

        products = append(products, product)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *Repository) ListFiltered(ctx context.Context, status domain.ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder, createdFrom, createdTo string) ([]*domain.Product, error) {
    query := `
        SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, version
        FROM product
        WHERE 1 = 1`
    var args []interface{}

    if status != "" {
        args = append(args, string(status))
        query += fmt.Sprintf(" AND status = $%d", len(args))
    }
    if category != "" {
        args = append(args, category)
        query += fmt.Sprintf(" AND category = $%d", len(args))
    }
    if priceFrom > 0 {
        args = append(args, priceFrom)
        query += fmt.Sprintf(" AND price >= $%d", len(args))
    }
    if priceTo > 0 {
        args = append(args, priceTo)
        query += fmt.Sprintf(" AND price <= $%d", len(args))
    }
    if createdFrom != "" {
        args = append(args, createdFrom)
        query += fmt.Sprintf(" AND created_at >= $%d", len(args))
    }
    if createdTo != "" {
        args = append(args, createdTo)
        query += fmt.Sprintf(" AND created_at <= $%d", len(args))
    }

    if sortBy == "price" {
        query += " ORDER BY price"
    } else {
        query += " ORDER BY created_at"
    }
    if sortOrder == "desc" {
        query += " DESC"
    } else {
        query += " ASC"
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]*domain.Product, 0)
    for rows.Next() {
        product, err := r.scanAndBuildProduct(rows)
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

func (r *Repository) SearchByName(ctx context.Context, q, searchIn string) ([]*domain.Product, error) {
    var where string
    switch searchIn {
    case "description":
        where = "WHERE description ILIKE '%' || $1 || '%'"
    case "all":
        where = "WHERE name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%'"
    default:
        where = "WHERE name ILIKE '%' || $1 || '%'"
    }

    rows, err := r.pool.Query(ctx, `
        SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, version
        FROM product
        `+where+`
        ORDER BY created_at ASC`, q)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]*domain.Product, 0)
    for rows.Next() {
        product, err := r.scanAndBuildProduct(rows)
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

// scanAndBuildProduct строит доменный товар из строки таблицы product.
func (r *Repository) scanAndBuildProduct(row pgx.Row) (*domain.Product, error) {
    var id, name, userID, category, description, status string
    var price, quantity, lowStockThreshold uint64
    var version int64
    if err := row.Scan(&id, &name, &userID, &category, &description, &price, &quantity, &lowStockThreshold, &status, &version); err != nil {
        return nil, err
    }

    product, err := domain.NewProduct(id)
    if err != nil {
        return nil, err
    }

    product.AddAndApplyEvent(events.NewEvent(version, domain.EventProductCreated{
        UserID:            userID,
        Name:              name,
        Category:          category,
        Description:       description,
        Price:             price,
        Quantity:          quantity,
        LowStockThreshold: lowStockThreshold,
    }))

    switch domain.ProductStatus(status) {
    case domain.ProductStatusApproved:
        product.AddAndApplyEvent(events.NewEvent(version+1, domain.EventProductApproved{Name: name}))
    case domain.ProductStatusRejected:
        product.AddAndApplyEvent(events.NewEvent(version+1, domain.EventProductRejected{Name: name}))
    case domain.ProductStatusDeleted:
        product.AddAndApplyEvent(events.NewEvent(version+1, domain.EventProductDeleted{}))
    case domain.ProductStatusBlocked:
        product.AddAndApplyEvent(events.NewEvent(version+1, domain.EventProductBlocked{}))
    }

    product.CleanEventList()
    product.MarkExists()

    return product, nil
}

func (r *Repository) Statistics(ctx context.Context, dateFrom, dateTo string) (domain.Stats, error) {
    query := `
        SELECT
            COUNT(*) FILTER (WHERE event = $1),
            COUNT(*) FILTER (WHERE event = $2),
            COUNT(*) FILTER (WHERE event = $3)
        FROM event`
    args := []interface{}{
        domain.EventTypeProductCreated,
        domain.EventTypeProductApproved,
        domain.EventTypeProductRejected,
    }

    var conds []string
    if dateFrom != "" {
        args = append(args, dateFrom)
        conds = append(conds, fmt.Sprintf("created_at >= $%d", len(args)))
    }
    if dateTo != "" {
        args = append(args, dateTo)
        conds = append(conds, fmt.Sprintf("created_at <= $%d", len(args)))
    }
    if len(conds) > 0 {
        query += " WHERE " + strings.Join(conds, " AND ")
    }

    var created, approved, rejected uint64
    if err := r.pool.QueryRow(ctx, query, args...).Scan(&created, &approved, &rejected); err != nil {
        return domain.Stats{}, err
    }

    stats := domain.Stats{
        PeriodStart:   dateFrom,
        PeriodEnd:     dateTo,
        TotalCreated:  created,
        TotalApproved: approved,
        TotalRejected: rejected,
    }

    byModerator, err := r.statisticsByModerator(ctx, dateFrom, dateTo)
    if err != nil {
        return domain.Stats{}, err
    }
    stats.ByModerator = byModerator

    return stats, nil
}

func (r *Repository) statisticsByModerator(ctx context.Context, dateFrom, dateTo string) ([]domain.ModeratorStat, error) {
    query := `
        SELECT
            payload->>'ModeratorID',
            COUNT(*) FILTER (WHERE event = $1),
            COUNT(*) FILTER (WHERE event = $2)
        FROM event
        WHERE event = $1 OR event = $2`
    args := []interface{}{
        domain.EventTypeProductApproved,
        domain.EventTypeProductRejected,
    }

    var conds []string
    if dateFrom != "" {
        args = append(args, dateFrom)
        conds = append(conds, fmt.Sprintf("created_at >= $%d", len(args)))
    }
    if dateTo != "" {
        args = append(args, dateTo)
        conds = append(conds, fmt.Sprintf("created_at <= $%d", len(args)))
    }
    if len(conds) > 0 {
        query += " AND " + strings.Join(conds, " AND ")
    }
    query += " GROUP BY payload->>'ModeratorID'"

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var result []domain.ModeratorStat
    for rows.Next() {
        var moderatorID string
        var approved, rejected uint64
        if err := rows.Scan(&moderatorID, &approved, &rejected); err != nil {
            return nil, err
        }
        result = append(result, domain.ModeratorStat{
            ModeratorID:   moderatorID,
            TotalApproved: approved,
            TotalRejected: rejected,
        })
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return result, nil
}

func (r *Repository) LoadHistory(ctx context.Context, id, dateFrom, dateTo string) ([]domain.HistoryRecord, error) {
    query := `
        SELECT id, event, payload
        FROM event
        WHERE entry_id = $1`
    args := []interface{}{id}

    var conds []string
    if dateFrom != "" {
        args = append(args, dateFrom)
        conds = append(conds, fmt.Sprintf("created_at >= $%d", len(args)))
    }
    if dateTo != "" {
        args = append(args, dateTo)
        conds = append(conds, fmt.Sprintf("created_at <= $%d", len(args)))
    }
    if len(conds) > 0 {
        query += " AND " + strings.Join(conds, " AND ")
    }
    query += " ORDER BY created_at ASC"

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var result []domain.HistoryRecord
    var version int64
    for rows.Next() {
        version++

        var eventID, eventType string
        var payload []byte
        if err := rows.Scan(&eventID, &eventType, &payload); err != nil {
            return nil, err
        }

        event, err := domain.EventFromStored(eventType, version, payload)
        if err != nil {
            return nil, err
        }

        result = append(result, domain.HistoryRecord{ID: eventID, Event: event})
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return result, nil
}
