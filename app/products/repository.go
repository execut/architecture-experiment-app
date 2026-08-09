package products

import (
    "context"
    "encoding/json"
    "errors"
    "strconv"
    "strings"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.ProductRepository = (*ProductRepository)(nil)

type ProductRepository struct {
    pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
    return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, product *domain.Product) error {
    _, err := r.pool.Exec(
        ctx,
        `INSERT INTO product (id, name, description, user_id, category, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason, version, idempotency_key) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NULLIF($13, ''))`,
        product.ID,
        product.Name,
        product.Description,
        product.UserID,
        product.Category,
        product.Price,
        product.Quantity,
        product.LowStockThreshold,
        product.Status,
        product.ApproveReason,
        product.RejectionReason,
        product.Version,
        product.IdempotencyKey,
    )
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            if product.IdempotencyKey != "" {
                // Дубликат по idempotency_key — тот же запрос повторяется, считаем успешным.
                return nil
            }

            if pgErr.ConstraintName == "product_pkey" {
                return domain.ErrProductAlreadyExists
            }
        }

        return err
    }

    if err := r.AddEvent(ctx, product.ID, domain.EventProductCreated, map[string]string{"name": product.Name}); err != nil {
        return err
    }

    if product.ApproveReason == domain.ProductApproveReasonAuto {
        if err := r.AddEvent(ctx, product.ID, domain.EventProductAutoApproved, map[string]string{
            "name":           product.Name,
            "approve_reason": string(product.ApproveReason),
        }); err != nil {
            return err
        }
    }

    return nil
}

func (r *ProductRepository) AddEvent(ctx context.Context, productID string, event domain.ProductEventType, payload map[string]string) error {
    payloadJSON, err := json.Marshal(payload)
    if err != nil {
        return err
    }

    _, err = r.pool.Exec(
        ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(),
        productID,
        string(event),
        payloadJSON,
    )

    return err
}

func (r *ProductRepository) Get(ctx context.Context, id string) (*domain.Product, error) {
    var product domain.Product

    err := r.pool.QueryRow(
        ctx,
        `SELECT id, name, user_id, category, price, quantity, low_stock_threshold, description, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version, created_at::text, COALESCE(updated_at, created_at)::text FROM product WHERE id = $1`,
        id,
    ).Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.Version, &product.CreatedAt, &product.UpdatedAt)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, domain.ErrProductNotFound
        }

        return nil, err
    }

    return &product, nil
}

func (r *ProductRepository) Update(ctx context.Context, product *domain.Product, expectedVersion int) error {
    commandTag, err := r.pool.Exec(
        ctx,
        `UPDATE product SET name = $1, category = $2, price = $3, quantity = $4, status = $5, approve_reason = $6, rejection_reason = $7, version = version + 1 WHERE id = $8 AND version = $9`,
        product.Name,
        product.Category,
        product.Price,
        product.Quantity,
        product.Status,
        product.ApproveReason,
        product.RejectionReason,
        product.ID,
        expectedVersion,
    )
    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return nil
}

func (r *ProductRepository) LoadEvents(ctx context.Context, productID string, eventType domain.ProductEventType, dateFrom string, dateTo string) ([]domain.ProductEvent, error) {
    query := `SELECT id, event, payload FROM event WHERE entry_id = $1`
    args := []any{productID}
    if eventType != "" {
        args = append(args, string(eventType))
        query += ` AND event = $2`
    }
    if dateFrom != "" {
        args = append(args, dateFrom)
        query += ` AND created_at >= $` + strconv.Itoa(len(args)) + `::timestamptz`
    }
    if dateTo != "" {
        args = append(args, dateTo)
        query += ` AND created_at <= $` + strconv.Itoa(len(args)) + `::timestamptz`
    }
    query += ` ORDER BY created_at`

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var events []domain.ProductEvent
    for rows.Next() {
        var eventID string
        var eventType domain.ProductEventType
        var payloadJSON []byte
        if err := rows.Scan(&eventID, &eventType, &payloadJSON); err != nil {
            return nil, err
        }

        var payload map[string]string
        if err := json.Unmarshal(payloadJSON, &payload); err != nil {
            return nil, err
        }

        quantity, _ := strconv.ParseUint(payload["quantity"], 10, 64)
        price, _ := strconv.ParseUint(payload["price"], 10, 64)

        events = append(events, domain.ProductEvent{
            ID:              eventID,
            Event:           eventType,
            Name:            payload["name"],
            ApproveReason:   domain.ProductApproveReason(payload["approve_reason"]),
            RejectionReason: domain.ProductRejectionReason(payload["rejection_reason"]),
            ModeratorID:     payload["moderator_id"],
            Quantity:        quantity,
            Price:           price,
            Reason:          payload["reason"],
        })
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return events, nil
}

func (r *ProductRepository) ListByStatus(ctx context.Context, status domain.ProductStatus) ([]domain.Product, error) {
    rows, err := r.pool.Query(
        ctx,
        `SELECT id, name, user_id, category, price, quantity, low_stock_threshold, description, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE status = $1 ORDER BY created_at`,
        status,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []domain.Product
    for rows.Next() {
        var product domain.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.Version); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *ProductRepository) ListByStatusWithPagination(ctx context.Context, status domain.ProductStatus, page uint64, limit uint64) ([]domain.Product, error) {
    query := `SELECT id, name, user_id, category, price, quantity, low_stock_threshold, description, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE status = $1 ORDER BY created_at`
    args := []any{string(status)}

    if limit > 0 {
        offset := uint64(0)
        if page > 1 {
            offset = (page - 1) * limit
        }
        args = append(args, limit, offset)
        query += ` LIMIT $2 OFFSET $3`
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []domain.Product
    for rows.Next() {
        var product domain.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.Version); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *ProductRepository) List(ctx context.Context, status domain.ProductStatus, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]domain.Product, error) {
    query := `SELECT id, name, user_id, category, price, quantity, low_stock_threshold, description, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product`
    var conditions []string
    var args []any

    if status != "" {
        args = append(args, string(status))
        conditions = append(conditions, "status = $"+strconv.Itoa(len(args)))
    }
    if category != "" {
        args = append(args, category)
        conditions = append(conditions, "category = $"+strconv.Itoa(len(args)))
    }
    if priceFrom > 0 {
        args = append(args, priceFrom)
        conditions = append(conditions, "price >= $"+strconv.Itoa(len(args)))
    }
    if priceTo > 0 {
        args = append(args, priceTo)
        conditions = append(conditions, "price <= $"+strconv.Itoa(len(args)))
    }
    if createdFrom != "" {
        args = append(args, createdFrom)
        conditions = append(conditions, "created_at >= $"+strconv.Itoa(len(args))+"::timestamptz")
    }
    if createdTo != "" {
        args = append(args, createdTo)
        conditions = append(conditions, "created_at <= $"+strconv.Itoa(len(args))+"::timestamptz")
    }

    if len(conditions) > 0 {
        query += " WHERE " + strings.Join(conditions, " AND ")
    }

    orderColumn := "created_at"
    if sortBy == "price" {
        orderColumn = "price"
    }

    orderDirection := "ASC"
    if strings.EqualFold(sortOrder, "desc") {
        orderDirection = "DESC"
    }

    query += " ORDER BY " + orderColumn + " " + orderDirection

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []domain.Product
    for rows.Next() {
        var product domain.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.Version); err != nil {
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
    query := `SELECT event, COUNT(*) FROM event`
    var conditions []string
    var args []any

    if dateFrom != "" {
        args = append(args, dateFrom)
        conditions = append(conditions, "created_at >= $"+strconv.Itoa(len(args))+"::timestamptz")
    }
    if dateTo != "" {
        args = append(args, dateTo)
        conditions = append(conditions, "created_at <= $"+strconv.Itoa(len(args))+"::timestamptz")
    }

    if len(conditions) > 0 {
        query += " WHERE " + strings.Join(conditions, " AND ")
    }
    query += " GROUP BY event"

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return domain.ModerationStats{}, err
    }
    defer rows.Close()

    var stats domain.ModerationStats
    for rows.Next() {
        var event domain.ProductEventType
        var count uint64
        if err := rows.Scan(&event, &count); err != nil {
            return domain.ModerationStats{}, err
        }

        switch event {
        case domain.EventProductCreated:
            stats.TotalCreated += count
        case domain.EventProductApproved, domain.EventProductAutoApproved:
            stats.TotalApproved += count
        case domain.EventProductRejected:
            stats.TotalRejected += count
        }
    }

    if err := rows.Err(); err != nil {
        return domain.ModerationStats{}, err
    }

    byModerator, err := r.moderationStatsByModerator(ctx, dateFrom, dateTo)
    if err != nil {
        return domain.ModerationStats{}, err
    }
    stats.ByModerator = byModerator

    return stats, nil
}

func (r *ProductRepository) moderationStatsByModerator(ctx context.Context, dateFrom string, dateTo string) ([]domain.ModeratorStat, error) {
    query := `SELECT COALESCE(payload->>'moderator_id', ''), event, COUNT(*) FROM event`
    var conditions []string
    var args []any

    if dateFrom != "" {
        args = append(args, dateFrom)
        conditions = append(conditions, "created_at >= $"+strconv.Itoa(len(args))+"::timestamptz")
    }
    if dateTo != "" {
        args = append(args, dateTo)
        conditions = append(conditions, "created_at <= $"+strconv.Itoa(len(args))+"::timestamptz")
    }
    args = append(args, string(domain.EventProductApproved), string(domain.EventProductAutoApproved), string(domain.EventProductRejected))
    conditions = append(conditions, "event IN ($"+strconv.Itoa(len(args)-2)+", $"+strconv.Itoa(len(args)-1)+", $"+strconv.Itoa(len(args))+")")

    if len(conditions) > 0 {
        query += " WHERE " + strings.Join(conditions, " AND ")
    }
    query += " GROUP BY payload->>'moderator_id', event"

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    byModerator := map[string]*domain.ModeratorStat{}
    for rows.Next() {
        var moderatorID string
        var event domain.ProductEventType
        var count uint64
        if err := rows.Scan(&moderatorID, &event, &count); err != nil {
            return nil, err
        }

        stat, ok := byModerator[moderatorID]
        if !ok {
            stat = &domain.ModeratorStat{ModeratorID: moderatorID}
            byModerator[moderatorID] = stat
        }

        switch event {
        case domain.EventProductApproved, domain.EventProductAutoApproved:
            stat.TotalApproved += count
        case domain.EventProductRejected:
            stat.TotalRejected += count
        }
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    result := make([]domain.ModeratorStat, 0, len(byModerator))
    for _, stat := range byModerator {
        result = append(result, *stat)
    }

    return result, nil
}

func (r *ProductRepository) SearchByName(ctx context.Context, query string) ([]domain.Product, error) {
    return r.Search(ctx, query, "name")
}

func (r *ProductRepository) Search(ctx context.Context, query string, searchIn string) ([]domain.Product, error) {
    where := "name ILIKE '%' || $1 || '%'"
    if searchIn == "description" {
        where = "description ILIKE '%' || $1 || '%'"
    } else if searchIn == "all" {
        where = "(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')"
    }

    rows, err := r.pool.Query(
        ctx,
        `SELECT id, name, user_id, category, price, quantity, low_stock_threshold, description, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE `+where+` ORDER BY created_at`,
        query,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []domain.Product
    for rows.Next() {
        var product domain.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Category, &product.Price, &product.Quantity, &product.LowStockThreshold, &product.Description, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.Version); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}
