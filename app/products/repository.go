package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "strings"
    "time"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"

    pevent "architecture-bricks/pkg/optimistic-locking/business-events/domain"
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

func (r *ProductRepository) Save(ctx context.Context, product *domain.Product) error {
    events := product.EventList()
    if len(events) == 0 {
        return r.writeEvents(ctx, product)
    }

    if _, ok := events[0].Payload().(domain.ProductCreated); ok {
        return r.insert(ctx, product)
    }

    return r.update(ctx, product)
}

func (r *ProductRepository) update(ctx context.Context, product *domain.Product) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product SET name = $2, category = $3, price = $4, quantity = $5, status = $6,
            approve_reason = $7, rejection_reason = $8, description = $9,
            deleted_at = CASE WHEN $6 = 'deleted' THEN COALESCE(deleted_at, NOW()) ELSE NULL END,
            blocked_at = CASE WHEN $6 = 'blocked' THEN COALESCE(blocked_at, NOW()) ELSE NULL END,
            version = $10
        WHERE id = $1 AND version = $11`,
        product.ID().String(),
        product.Name(),
        product.Category(),
        product.Price(),
        product.Quantity(),
        string(product.Status()),
        string(product.ApproveReason()),
        string(product.RejectionReason()),
        product.Description(),
        product.Version(),
        product.BaseVersion(),
    )
    if err != nil {
        return err
    }

    if tag.RowsAffected() > 0 {
        return r.writeEvents(ctx, product)
    }

    var exists bool
    if err := r.pool.QueryRow(ctx, `
        SELECT EXISTS(SELECT 1 FROM product WHERE id = $1)`,
        product.ID().String(),
    ).Scan(&exists); err != nil {
        return err
    }

    if exists {
        return contract.ErrProductAlreadyChanged
    }

    return contract.ErrProductNotFound
}

func (r *ProductRepository) insert(ctx context.Context, product *domain.Product) error {
    _, err := r.pool.Exec(ctx, `
        INSERT INTO product (id, name, user_id, category, price, quantity, status, approve_reason, rejection_reason, description, idempotency_key, version)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
        product.ID().String(),
        product.Name(),
        product.UserID().String(),
        product.Category(),
        product.Price(),
        product.Quantity(),
        string(product.Status()),
        string(product.ApproveReason()),
        string(product.RejectionReason()),
        product.Description(),
        nullableString(product.IdempotencyKey()),
        product.Version(),
    )
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    return r.writeEvents(ctx, product)
}

func (r *ProductRepository) writeEvents(ctx context.Context, product *domain.Product) error {
    for _, event := range product.EventList() {
        payload, err := json.Marshal(event.Payload())
        if err != nil {
            return err
        }

        eventName := "product_updated"
        switch event.Payload().(type) {
        case domain.ProductCreated:
            eventName = "product_created"
        case domain.ProductApproved:
            eventName = "product_approved"
        case domain.ProductRejected:
            eventName = "product_rejected"
        case domain.ProductAutoApproved:
            eventName = "product_auto_approved"
        case domain.ProductDeleted:
            eventName = "product_deleted"
        case domain.ProductRestored:
            eventName = "product_restored"
        case domain.ProductPriceChanged:
            eventName = "product_price_changed"
        case domain.ProductQuantityChanged:
            eventName = "product_quantity_changed"
        case domain.ProductBlocked:
            eventName = "product_blocked"
        case domain.ProductUnblocked:
            eventName = "product_unblocked"
        case domain.ProductAutoRejected:
            eventName = "product_auto_rejected"
        }

        if _, err := r.pool.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload)
            VALUES ($1, $2, $3, $4)`,
            uuid.NewString(),
            product.ID().String(),
            eventName,
            payload,
        ); err != nil {
            return err
        }
    }

    product.CleanEventList()

    return nil
}

func (r *ProductRepository) History(ctx context.Context, id domain.ProductID, eventType string, dateFrom string, dateTo string) ([]domain.ProductHistoryRow, error) {
    query := `
        SELECT id, event, payload
        FROM event
        WHERE entry_id = $1`
    args := []interface{}{id.String()}

    if eventType != "" {
        args = append(args, eventType)
        query += fmt.Sprintf(" AND event = $%d", len(args))
    }

    if dateFrom != "" {
        args = append(args, parseDate(dateFrom, time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)))
        query += fmt.Sprintf(" AND created_at >= $%d", len(args))
    }

    if dateTo != "" {
        args = append(args, parseDate(dateTo, time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)))
        query += fmt.Sprintf(" AND created_at <= $%d", len(args))
    }

    query += " ORDER BY created_at ASC"

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var history []domain.ProductHistoryRow

    for rows.Next() {
        var eventID string
        var eventName string
        var payload []byte

        if err := rows.Scan(&eventID, &eventName, &payload); err != nil {
            return nil, err
        }

        row, err := mapHistoryEvent(eventID, eventName, payload)
        if err != nil {
            return nil, err
        }

        history = append(history, row)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return history, nil
}

func mapHistoryEvent(eventID string, eventName string, payload []byte) (domain.ProductHistoryRow, error) {
    row := domain.ProductHistoryRow{Event: eventName}

    switch eventName {
    case "product_created":
        var e domain.ProductCreated
        if err := json.Unmarshal(payload, &e); err != nil {
            return domain.ProductHistoryRow{}, err
        }
        row.Name = e.Name
    case "product_updated":
        var e domain.ProductUpdated
        if err := json.Unmarshal(payload, &e); err != nil {
            return domain.ProductHistoryRow{}, err
        }
        row.Name = e.Name
    case "product_auto_approved":
        var e domain.ProductAutoApproved
        if err := json.Unmarshal(payload, &e); err != nil {
            return domain.ProductHistoryRow{}, err
        }
        row.Name = e.Name
        row.ApproveReason = e.ApproveReason
    case "product_approved":
        var e domain.ProductApproved
        if err := json.Unmarshal(payload, &e); err != nil {
            return domain.ProductHistoryRow{}, err
        }
        row.ModeratorID = e.ModeratorID.String()
        row.Name = e.Name
        row.ApproveReason = e.ApproveReason
    case "product_price_changed":
        var e domain.ProductPriceChanged
        if err := json.Unmarshal(payload, &e); err != nil {
            return domain.ProductHistoryRow{}, err
        }
        row.Price = e.Price
    case "product_quantity_changed":
        var e domain.ProductQuantityChanged
        if err := json.Unmarshal(payload, &e); err != nil {
            return domain.ProductHistoryRow{}, err
        }
        row.Quantity = e.Quantity
    case "product_rejected":
        var e domain.ProductRejected
        if err := json.Unmarshal(payload, &e); err != nil {
            return domain.ProductHistoryRow{}, err
        }
        row.ModeratorID = e.ModeratorID.String()
        row.Name = e.Name
        row.RejectionReason = e.RejectionReason
    case "product_blocked":
        var e domain.ProductBlocked
        if err := json.Unmarshal(payload, &e); err != nil {
            return domain.ProductHistoryRow{}, err
        }
        row.Reason = e.Reason
    case "product_deleted":
        var e domain.ProductDeleted
        if err := json.Unmarshal(payload, &e); err != nil {
            return domain.ProductHistoryRow{}, err
        }
        row.Reason = e.Reason
    }

    if eventName != "product_quantity_changed" && eventName != "product_price_changed" {
        row.ID = eventID
    }

    return row, nil
}

func (r *ProductRepository) Load(ctx context.Context, product *domain.Product) error {
    var name string
    var category string
    var description string
    var userID string
    var status string
    var approveReason string
    var rejectionReason string
    var price uint64
    var quantity uint64
    var createdAt time.Time
    var updatedAt time.Time
    var version int64

    err := r.pool.QueryRow(ctx, `
        SELECT name, category, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), price, quantity, description, created_at, COALESCE(updated_at, created_at), version
        FROM product
        WHERE id = $1`,
        product.ID().String(),
    ).Scan(&name, &category, &userID, &status, &approveReason, &rejectionReason, &price, &quantity, &description, &createdAt, &updatedAt, &version)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    uid, err := domain.NewUserID(userID)
    if err != nil {
        return err
    }

    product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductCreated{
        UserID:      uid,
        Name:        name,
        Category:    category,
        Description: description,
        Price:       price,
        Quantity:    quantity,
        CreatedAt:   createdAt,
        UpdatedAt:   updatedAt,
    }))

    switch domain.ProductStatus(status) {
    case domain.ProductStatusApproved:
        product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductApproved{
            ApproveReason: domain.ProductApproveReason(approveReason),
        }))
    case domain.ProductStatusRejected:
        product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductRejected{
            RejectionReason: domain.ProductRejectionReason(rejectionReason),
        }))
    case domain.ProductStatusDeleted:
        product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductDeleted{}))
    case domain.ProductStatusBlocked:
        product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductBlocked{}))
    }

    product.SetBaseVersion(version)
    product.CleanEventList()

    return nil
}

func (r *ProductRepository) PendingProducts(ctx context.Context, limit int, offset int) ([]*domain.Product, error) {
    return r.queryProducts(ctx, "pending", "", 0, 0, "", "", "", "", limit, offset)
}

func (r *ProductRepository) RejectedProducts(ctx context.Context) ([]*domain.Product, error) {
    return r.queryProducts(ctx, "rejected", "", 0, 0, "", "", "", "", 0, 0)
}

func (r *ProductRepository) ListProducts(ctx context.Context, status domain.ProductStatus, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]*domain.Product, error) {
    return r.queryProducts(ctx, string(status), category, priceFrom, priceTo, sortBy, sortOrder, createdFrom, createdTo, 0, 0)
}

func (r *ProductRepository) SearchProducts(ctx context.Context, query string, searchIn string) ([]*domain.Product, error) {
    col := "name"
    if searchIn == "description" {
        col = "description"
    }

    rows, err := r.pool.Query(ctx, `
        SELECT id, name, category, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), price, quantity, description, version
        FROM product
        WHERE `+col+` ILIKE $1`, "%"+query+"%")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []*domain.Product

    for rows.Next() {
        product, err := scanProductRow(rows)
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

func (r *ProductRepository) queryProducts(ctx context.Context, status string, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string, limit int, offset int) ([]*domain.Product, error) {
    query := `
        SELECT id, name, category, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), price, quantity, description, version
        FROM product`
    var conds []string
    var args []interface{}

    if status != "" {
        args = append(args, status)
        conds = append(conds, fmt.Sprintf("status = $%d", len(args)))
    }

    if category != "" {
        args = append(args, category)
        conds = append(conds, fmt.Sprintf("category = $%d", len(args)))
    }

    if priceFrom > 0 {
        args = append(args, priceFrom)
        conds = append(conds, fmt.Sprintf("price >= $%d", len(args)))
    }

    if priceTo > 0 {
        args = append(args, priceTo)
        conds = append(conds, fmt.Sprintf("price <= $%d", len(args)))
    }

    if createdFrom != "" {
        args = append(args, parseDate(createdFrom, time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)))
        conds = append(conds, fmt.Sprintf("created_at >= $%d", len(args)))
    }

    if createdTo != "" {
        args = append(args, parseDate(createdTo, time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)))
        conds = append(conds, fmt.Sprintf("created_at <= $%d", len(args)))
    }

    if len(conds) > 0 {
        query += " WHERE " + strings.Join(conds, " AND ")
    }

    if (sortBy == "price" || sortBy == "created_at") && (sortOrder == "asc" || sortOrder == "desc") {
        query += " ORDER BY " + sortBy + " " + sortOrder
    }

    if limit > 0 {
        args = append(args, limit, offset)
        query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)-1, len(args))
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []*domain.Product

    for rows.Next() {
        product, err := scanProductRow(rows)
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

func scanProductRow(row pgx.Row) (*domain.Product, error) {
    var id, name, category, description, userID, status, approveReason, rejectionReason string
    var price uint64
    var quantity uint64
    var version int64

    if err := row.Scan(&id, &name, &category, &userID, &status, &approveReason, &rejectionReason, &price, &quantity, &description, &version); err != nil {
        return nil, err
    }

    pid, err := domain.NewProductID(id)
    if err != nil {
        return nil, err
    }

    uid, err := domain.NewUserID(userID)
    if err != nil {
        return nil, err
    }

    product := domain.NewProduct(pid)
    product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductCreated{
        UserID:      uid,
        Name:        name,
        Category:    category,
        Description: description,
        Price:       price,
        Quantity:    quantity,
    }))

    switch domain.ProductStatus(status) {
    case domain.ProductStatusApproved:
        product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductApproved{
            ApproveReason: domain.ProductApproveReason(approveReason),
        }))
    case domain.ProductStatusRejected:
        product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductRejected{
            RejectionReason: domain.ProductRejectionReason(rejectionReason),
        }))
    case domain.ProductStatusDeleted:
        product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductDeleted{}))
    case domain.ProductStatusBlocked:
        product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductBlocked{}))
    }

    product.CleanEventList()

    return product, nil
}

func (r *ProductRepository) ModerationStatistics(ctx context.Context, dateFrom string, dateTo string) (domain.ModerationStats, error) {
    from := parseDate(dateFrom, time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC))
    to := parseDate(dateTo, time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC))

    stats := domain.ModerationStats{
        PeriodStart: dateFrom,
        PeriodEnd:   dateTo,
    }

    if err := r.pool.QueryRow(ctx, `
        SELECT COUNT(*) FROM product
        WHERE created_at >= $1 AND created_at <= $2`, from, to).Scan(&stats.TotalCreated); err != nil {
        return domain.ModerationStats{}, err
    }

    if err := r.pool.QueryRow(ctx, `
        SELECT COUNT(*) FROM event
        WHERE event = 'product_approved' AND created_at >= $1 AND created_at <= $2`, from, to).Scan(&stats.TotalApproved); err != nil {
        return domain.ModerationStats{}, err
    }

    if err := r.pool.QueryRow(ctx, `
        SELECT COUNT(*) FROM event
        WHERE event = 'product_rejected' AND created_at >= $1 AND created_at <= $2`, from, to).Scan(&stats.TotalRejected); err != nil {
        return domain.ModerationStats{}, err
    }

    byModerator, err := r.moderatorBreakdown(ctx, from, to)
    if err != nil {
        return domain.ModerationStats{}, err
    }
    stats.ByModerator = byModerator

    return stats, nil
}

func (r *ProductRepository) moderatorBreakdown(ctx context.Context, from time.Time, to time.Time) ([]domain.ModeratorStat, error) {
    rows, err := r.pool.Query(ctx, `
        SELECT event, payload FROM event
        WHERE event IN ('product_approved', 'product_rejected')
          AND created_at >= $1 AND created_at <= $2`, from, to)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    byModerator := map[string]*domain.ModeratorStat{}

    for rows.Next() {
        var eventName string
        var payload []byte

        if err := rows.Scan(&eventName, &payload); err != nil {
            return nil, err
        }

        if eventName == "product_approved" {
            var e domain.ProductApproved
            if err := json.Unmarshal(payload, &e); err != nil {
                return nil, err
            }
            stat := byModerator[e.ModeratorID.String()]
            if stat == nil {
                stat = &domain.ModeratorStat{ModeratorID: e.ModeratorID.String()}
                byModerator[e.ModeratorID.String()] = stat
            }
            stat.TotalApproved++
        } else if eventName == "product_rejected" {
            var e domain.ProductRejected
            if err := json.Unmarshal(payload, &e); err != nil {
                return nil, err
            }
            stat := byModerator[e.ModeratorID.String()]
            if stat == nil {
                stat = &domain.ModeratorStat{ModeratorID: e.ModeratorID.String()}
                byModerator[e.ModeratorID.String()] = stat
            }
            stat.TotalRejected++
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

func parseDate(value string, fallback time.Time) time.Time {
    if value == "" {
        return fallback
    }

    parsed, err := time.Parse("2006-01-02", value)
    if err != nil {
        return fallback
    }

    return parsed
}

func nullableString(value string) *string {
    if value == "" {
        return nil
    }

    return &value
}

func (r *ProductRepository) ExistsByIdempotencyKey(ctx context.Context, key string) (bool, error) {
    if key == "" {
        return false, nil
    }

    var exists bool
    err := r.pool.QueryRow(ctx, `
        SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)`, key).Scan(&exists)

    return exists, err
}

func (r *ProductRepository) CountRejections(ctx context.Context, id domain.ProductID) (int, error) {
    var count int
    err := r.pool.QueryRow(ctx, `
        SELECT COUNT(*) FROM event
        WHERE entry_id = $1 AND event = 'product_rejected'`, id.String()).Scan(&count)

    return count, err
}
