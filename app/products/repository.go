package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "strings"

    "architecture-bricks/app/products/domain"
    eventdomain "architecture-bricks/pkg/optimistic-locking/business-events/domain"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.Repository = (*ProductRepository)(nil)

type ProductRepository struct {
    conn *pgxpool.Pool
}

func NewProductRepository(conn *pgxpool.Pool) *ProductRepository {
    return &ProductRepository{conn: conn}
}

func (r *ProductRepository) Save(ctx context.Context, product *domain.Product) error {
    for _, event := range product.EventList() {
        switch event.Payload().(type) {
        case domain.ProductCreated:
            if err := r.insertProduct(ctx, product, event); err != nil {
                return err
            }
        case domain.ProductUpdated, domain.ProductApproved, domain.ProductRejected, domain.ProductAutoApproved, domain.ProductDeleted, domain.ProductRestored, domain.ProductPriceChanged, domain.ProductQuantityChanged, domain.ProductBlocked, domain.ProductUnblocked:
            if err := r.updateProduct(ctx, product, event); err != nil {
                return err
            }
        }

        if err := r.writeEvent(ctx, product.ID(), event); err != nil {
            return err
        }
    }

    product.CleanEventList()

    return nil
}

func (r *ProductRepository) insertProduct(ctx context.Context, product *domain.Product, event eventdomain.Event) error {
    _, err := r.conn.Exec(ctx, `INSERT INTO product (id, name, user_id, category, price, quantity, low_stock_threshold, description, idempotency_key, status, version) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''), $10, $11)`,
        product.ID(), product.Name(), product.UserID(), product.Category(), product.Price(), product.Quantity(), product.LowStockThreshold(), product.Description(), product.IdempotencyKey(), product.Status(), event.Version())
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return domain.ErrProductAlreadyExists
        }

        return err
    }

    return nil
}

func (r *ProductRepository) updateProduct(ctx context.Context, product *domain.Product, event eventdomain.Event) error {
    tag, err := r.conn.Exec(ctx,
        `UPDATE product SET name = $1, status = $2, approve_reason = $3, rejection_reason = $4, price = $5, quantity = $6, category = $7, description = $8, version = version + 1 WHERE id = $9 AND version = $10`,
        product.Name(), product.Status(), product.ApproveReason(), product.RejectionReason(), product.Price(), product.Quantity(), product.Category(), product.Description(), product.ID(), event.Version()-1)
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return nil
}

func (r *ProductRepository) writeEvent(ctx context.Context, entryID string, event eventdomain.Event) error {
    payload, err := json.Marshal(event.Payload())
    if err != nil {
        return err
    }

    _, err = r.conn.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), entryID, eventType(event.Payload()), payload)

    return err
}

func (r *ProductRepository) Load(ctx context.Context, product *domain.Product) error {
    rows, err := r.conn.Query(ctx, `SELECT event, payload FROM event WHERE entry_id = $1 ORDER BY created_at`, product.ID())
    if err != nil {
        return err
    }
    defer rows.Close()

    found := false
    version := int64(1)
    for rows.Next() {
        found = true

        var eventType string
        var payload []byte
        if err := rows.Scan(&eventType, &payload); err != nil {
            return err
        }

        event, err := decodeEvent(eventType, payload, version)
        if err != nil {
            return err
        }

        product.AddAndApplyEvent(event)
        version++
    }
    if err := rows.Err(); err != nil {
        return err
    }

    if !found {
        return domain.ErrProductNotFound
    }

    product.CleanEventList()

    return nil
}

func (r *ProductRepository) History(ctx context.Context, productID string, eventType string, dateFrom string, dateTo string) ([]domain.HistoryRow, error) {
    query := `SELECT id, event, payload FROM event WHERE entry_id = $1`
    args := []interface{}{productID}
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

    rows, err := r.conn.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    result := make([]domain.HistoryRow, 0)
    for rows.Next() {
        var id, eventType string
        var payload []byte
        if err := rows.Scan(&id, &eventType, &payload); err != nil {
            return nil, err
        }

        row, err := historyRow(id, eventType, payload)
        if err != nil {
            return nil, err
        }

        result = append(result, row)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return result, nil
}

func (r *ProductRepository) Pending(ctx context.Context, page uint64, limit uint64) ([]*domain.Product, error) {
    query := `SELECT id, name, user_id, category, price, quantity, low_stock_threshold, description, status, approve_reason, rejection_reason FROM product WHERE status = 'pending'`
    args := make([]interface{}, 0)
    if limit > 0 {
        args = append(args, limit)
        query += fmt.Sprintf(" LIMIT $%d", len(args))
        args = append(args, (page-1)*limit)
        query += fmt.Sprintf(" OFFSET $%d", len(args))
    }

    rows, err := r.conn.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return scanProducts(rows)
}

func (r *ProductRepository) Rejected(ctx context.Context) ([]*domain.Product, error) {
    return r.byStatus(ctx, "rejected")
}

func (r *ProductRepository) List(ctx context.Context, status string, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]*domain.Product, error) {
    query := `SELECT id, name, user_id, category, price, quantity, low_stock_threshold, description, status, approve_reason, rejection_reason FROM product`
    conditions := make([]string, 0)
    args := make([]interface{}, 0)
    if status != "" {
        args = append(args, status)
        conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
    }
    if category != "" {
        args = append(args, category)
        conditions = append(conditions, fmt.Sprintf("category = $%d", len(args)))
    }
    if priceFrom > 0 {
        args = append(args, priceFrom)
        conditions = append(conditions, fmt.Sprintf("price >= $%d", len(args)))
    }
    if priceTo > 0 {
        args = append(args, priceTo)
        conditions = append(conditions, fmt.Sprintf("price <= $%d", len(args)))
    }
    if createdFrom != "" {
        args = append(args, createdFrom)
        conditions = append(conditions, fmt.Sprintf("created_at >= $%d", len(args)))
    }
    if createdTo != "" {
        args = append(args, createdTo)
        conditions = append(conditions, fmt.Sprintf("created_at <= $%d", len(args)))
    }
    if len(conditions) > 0 {
        query += " WHERE " + strings.Join(conditions, " AND ")
    }
    if sortBy != "" {
        query += " ORDER BY " + sortColumn(sortBy) + " " + sortDirection(sortOrder)
    }

    rows, err := r.conn.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return scanProducts(rows)
}

func (r *ProductRepository) ModerationStatistics(ctx context.Context, dateFrom string, dateTo string) (domain.ModerationStats, error) {
    var stats domain.ModerationStats

    err := r.conn.QueryRow(ctx,
        `SELECT COUNT(*) FROM product WHERE created_at >= $1 AND created_at <= $2`, dateFrom, dateTo).Scan(&stats.TotalCreated)
    if err != nil {
        return domain.ModerationStats{}, err
    }

    err = r.conn.QueryRow(ctx,
        `SELECT COUNT(*) FROM event WHERE event = 'product_approved' AND created_at >= $1 AND created_at <= $2`, dateFrom, dateTo).Scan(&stats.TotalApproved)
    if err != nil {
        return domain.ModerationStats{}, err
    }

    err = r.conn.QueryRow(ctx,
        `SELECT COUNT(*) FROM event WHERE event = 'product_rejected' AND created_at >= $1 AND created_at <= $2`, dateFrom, dateTo).Scan(&stats.TotalRejected)
    if err != nil {
        return domain.ModerationStats{}, err
    }

    rows, err := r.conn.Query(ctx,
        `SELECT COALESCE(payload->>'ModeratorID', ''), event, COUNT(*) FROM event
         WHERE event IN ('product_approved', 'product_rejected') AND created_at >= $1 AND created_at <= $2
         GROUP BY payload->>'ModeratorID', event`, dateFrom, dateTo)
    if err != nil {
        return domain.ModerationStats{}, err
    }
    defer rows.Close()

    byModerator := make(map[string]*domain.ModeratorStat)
    order := make([]string, 0)
    for rows.Next() {
        var moderatorID, event string
        var count uint64
        if err := rows.Scan(&moderatorID, &event, &count); err != nil {
            return domain.ModerationStats{}, err
        }

        stat, ok := byModerator[moderatorID]
        if !ok {
            stat = &domain.ModeratorStat{ModeratorID: moderatorID}
            byModerator[moderatorID] = stat
            order = append(order, moderatorID)
        }
        if event == "product_approved" {
            stat.TotalApproved = count
        } else {
            stat.TotalRejected = count
        }
    }
    if err := rows.Err(); err != nil {
        return domain.ModerationStats{}, err
    }

    for _, moderatorID := range order {
        stats.ByModerator = append(stats.ByModerator, *byModerator[moderatorID])
    }

    return stats, nil
}

func (r *ProductRepository) Timestamps(ctx context.Context, productID string) (string, string, error) {
    var createdAt string
    var updatedAt string
    err := r.conn.QueryRow(ctx,
        `SELECT created_at::text, COALESCE(updated_at, created_at)::text FROM product WHERE id = $1`, productID).Scan(&createdAt, &updatedAt)
    if err != nil {
        return "", "", err
    }

    return createdAt, updatedAt, nil
}

func (r *ProductRepository) ExistsByKey(ctx context.Context, idempotencyKey string) (bool, error) {
    var exists bool
    err := r.conn.QueryRow(ctx,
        `SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)`, idempotencyKey).Scan(&exists)
    if err != nil {
        return false, err
    }

    return exists, nil
}

func sortColumn(sortBy string) string {
    switch sortBy {
    case "price":
        return "price"
    case "created_at":
        return "created_at"
    default:
        return "price"
    }
}

func sortDirection(sortOrder string) string {
    if sortOrder == "desc" {
        return "DESC"
    }

    return "ASC"
}

func (r *ProductRepository) Search(ctx context.Context, query string, searchIn string) ([]*domain.Product, error) {
    var condition string
    switch searchIn {
    case "description":
        condition = "description ILIKE '%' || $1 || '%'"
    case "name":
        condition = "name ILIKE '%' || $1 || '%'"
    default:
        condition = "(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')"
    }

    rows, err := r.conn.Query(ctx,
        `SELECT id, name, user_id, category, price, quantity, low_stock_threshold, description, status, approve_reason, rejection_reason FROM product WHERE `+condition, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return scanProducts(rows)
}

func (r *ProductRepository) byStatus(ctx context.Context, status string) ([]*domain.Product, error) {
    rows, err := r.conn.Query(ctx,
        `SELECT id, name, user_id, category, price, quantity, low_stock_threshold, description, status, approve_reason, rejection_reason FROM product WHERE status = $1`, status)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return scanProducts(rows)
}

func scanProducts(rows pgx.Rows) ([]*domain.Product, error) {
    result := make([]*domain.Product, 0)
    for rows.Next() {
        var id, name, userID, category, description, status string
        var price, quantity, lowStockThreshold uint64
        var approveReason, rejectionReason *string
        if err := rows.Scan(&id, &name, &userID, &category, &price, &quantity, &lowStockThreshold, &description, &status, &approveReason, &rejectionReason); err != nil {
            return nil, err
        }

        product, err := domain.NewProduct(id)
        if err != nil {
            return nil, err
        }

        product.ApplySnapshot(name, userID, category, price, quantity, lowStockThreshold, description, status, strPtr(approveReason), strPtr(rejectionReason))
        result = append(result, product)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return result, nil
}

func strPtr(s *string) string {
    if s == nil {
        return ""
    }

    return *s
}

func historyRow(id string, eventType string, payload []byte) (domain.HistoryRow, error) {
    switch eventType {
    case "product_created":
        var p domain.ProductCreated
        if err := json.Unmarshal(payload, &p); err != nil {
            return domain.HistoryRow{}, err
        }

        return domain.HistoryRow{ID: id, Event: eventType, Name: p.Name}, nil
    case "product_updated":
        var p domain.ProductUpdated
        if err := json.Unmarshal(payload, &p); err != nil {
            return domain.HistoryRow{}, err
        }

        return domain.HistoryRow{ID: id, Event: eventType, Name: p.Name}, nil
    case "product_approved":
        var p domain.ProductApproved
        if err := json.Unmarshal(payload, &p); err != nil {
            return domain.HistoryRow{}, err
        }

        return domain.HistoryRow{ID: id, Event: eventType, Name: p.Name, ModeratorID: p.ModeratorID, ApproveReason: p.ApproveReason}, nil
    case "product_rejected":
        var p domain.ProductRejected
        if err := json.Unmarshal(payload, &p); err != nil {
            return domain.HistoryRow{}, err
        }

        return domain.HistoryRow{ID: id, Event: eventType, Name: p.Name, ModeratorID: p.ModeratorID, RejectionReason: p.RejectionReason}, nil
    case "product_auto_approved":
        var p domain.ProductAutoApproved
        if err := json.Unmarshal(payload, &p); err != nil {
            return domain.HistoryRow{}, err
        }

        return domain.HistoryRow{ID: id, Event: eventType, Name: p.Name, ApproveReason: p.ApproveReason}, nil
    case "product_quantity_changed":
        var p domain.ProductQuantityChanged
        if err := json.Unmarshal(payload, &p); err != nil {
            return domain.HistoryRow{}, err
        }

        return domain.HistoryRow{Event: eventType, Quantity: p.Quantity}, nil
    case "product_price_changed":
        var p domain.ProductPriceChanged
        if err := json.Unmarshal(payload, &p); err != nil {
            return domain.HistoryRow{}, err
        }

        return domain.HistoryRow{Event: eventType, Price: p.Price}, nil
    case "product_blocked":
        var p domain.ProductBlocked
        if err := json.Unmarshal(payload, &p); err != nil {
            return domain.HistoryRow{}, err
        }

        return domain.HistoryRow{ID: id, Event: eventType, Reason: p.Reason}, nil
    case "product_deleted":
        var p domain.ProductDeleted
        if err := json.Unmarshal(payload, &p); err != nil {
            return domain.HistoryRow{}, err
        }

        return domain.HistoryRow{ID: id, Event: eventType, Reason: p.Reason}, nil
    default:
        return domain.HistoryRow{ID: id, Event: eventType}, nil
    }
}

func eventType(payload interface{}) string {
    switch payload.(type) {
    case domain.ProductCreated:
        return "product_created"
    case domain.ProductUpdated:
        return "product_updated"
    case domain.ProductApproved:
        return "product_approved"
    case domain.ProductRejected:
        return "product_rejected"
    case domain.ProductAutoApproved:
        return "product_auto_approved"
    case domain.ProductDeleted:
        return "product_deleted"
    case domain.ProductRestored:
        return "product_restored"
    case domain.ProductPriceChanged:
        return "product_price_changed"
    case domain.ProductQuantityChanged:
        return "product_quantity_changed"
    case domain.ProductBlocked:
        return "product_blocked"
    case domain.ProductUnblocked:
        return "product_unblocked"
    default:
        return ""
    }
}

func decodeEvent(eventType string, payload []byte, version int64) (eventdomain.Event, error) {
    switch eventType {
    case "product_created":
        var p domain.ProductCreated
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_updated":
        var p domain.ProductUpdated
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_approved":
        var p domain.ProductApproved
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_rejected":
        var p domain.ProductRejected
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_auto_approved":
        var p domain.ProductAutoApproved
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_deleted":
        var p domain.ProductDeleted
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_restored":
        var p domain.ProductRestored
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_price_changed":
        var p domain.ProductPriceChanged
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_quantity_changed":
        var p domain.ProductQuantityChanged
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_blocked":
        var p domain.ProductBlocked
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_unblocked":
        var p domain.ProductUnblocked
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    default:
        return eventdomain.Event{}, fmt.Errorf("unknown event type %q", eventType)
    }
}
