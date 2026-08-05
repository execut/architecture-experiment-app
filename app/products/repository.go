package products

import (
    "context"
    "encoding/json"
    "errors"

    "architecture-bricks/app/products/domain"
    eventsdomain "architecture-bricks/pkg/optimistic-locking/business-events/domain"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.Repository = (*repository)(nil)

type repository struct {
    pool *pgxpool.Pool
}

func newRepository(pool *pgxpool.Pool) *repository {
    return &repository{pool: pool}
}

func (r *repository) Load(ctx context.Context, product *domain.Product) error {
    var (
        id              string
        userID          string
        name            string
        category        string
        description     string
        price           uint64
        quantity        uint64
        createdAt       string
        updatedAt       string
        previouslyRejected bool
        status          domain.ProductStatus
        approveReason   domain.ProductApproveReason
        rejectionReason domain.ProductRejectionReason
        version         int64
    )

    err := r.pool.QueryRow(ctx,
        `SELECT id, user_id, name, category, description, price, quantity, created_at::text, COALESCE(updated_at::text, ''), EXISTS(SELECT 1 FROM event WHERE entry_id = product.id AND event = 'product_rejected'), status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE id = $1`,
        product.ID(),
    ).Scan(&id, &userID, &name, &category, &description, &price, &quantity, &createdAt, &updatedAt, &previouslyRejected, &status, &approveReason, &rejectionReason, &version)
    if errors.Is(err, pgx.ErrNoRows) {
        return domain.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    product.AddAndApplyEvent(eventsdomain.NewEvent(version, domain.ProductLoaded{
        ID:                id,
        UserID:            userID,
        Name:              name,
        Category:          category,
        Description:       description,
        Price:             price,
        Quantity:          quantity,
        CreatedAt:         createdAt,
        UpdatedAt:         updatedAt,
        PreviouslyRejected: previouslyRejected,
        Status:            status,
        ApproveReason:     approveReason,
        RejectionReason:   rejectionReason,
    }))
    product.CleanEventList()

    return nil
}

func (r *repository) Save(ctx context.Context, product *domain.Product) error {
    for _, event := range product.EventList() {
        switch e := event.Payload().(type) {
        case domain.ProductCreated:
            if err := r.saveCreatedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductUpdated:
            if err := r.saveUpdatedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductApproved:
            if err := r.saveApprovedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductAutoApproved:
            if err := r.saveAutoApprovedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductRejected:
            if err := r.saveRejectedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductDeleted:
            if err := r.saveDeletedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductRestored:
            if err := r.saveRestoredProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductPriceChanged:
            if err := r.saveUpdatedPriceProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductQuantityChanged:
            if err := r.saveUpdatedQuantityProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductBlocked:
            if err := r.saveBlockedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductUnblocked:
            if err := r.saveUnblockedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        }
    }

    product.CleanEventList()

    return nil
}

func (r *repository) saveCreatedProduct(
    ctx context.Context,
    event domain.ProductCreated,
    version int64,
) error {
    idempotencyKey := any(event.IdempotencyKey)
    if event.IdempotencyKey == "" {
        idempotencyKey = nil
    }

    _, err := r.pool.Exec(ctx,
        `INSERT INTO product (id, name, user_id, status, category, description, price, quantity, updated_at, idempotency_key, version) VALUES ($1, $2, $3, 'pending', $4, $5, $6, $7, NOW(), $8, $9)`,
        event.ID, event.Name, event.UserID, event.Category, event.Description, event.Price, event.Quantity, idempotencyKey, version,
    )
    if err != nil {
        return r.mapCreateError(err, event.IdempotencyKey)
    }

    return r.saveEvent(ctx, event.ID, "product_created", event)
}

func (r *repository) saveEvent(
    ctx context.Context,
    entryID string,
    eventName string,
    payload interface{},
) error {
    payloadJSON, err := json.Marshal(payload)
    if err != nil {
        return err
    }

    _, err = r.pool.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), entryID, eventName, payloadJSON,
    )

    return err
}

func (r *repository) saveUpdatedProduct(
    ctx context.Context,
    event domain.ProductUpdated,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET name = $1, user_id = $2, category = $3, price = $4, quantity = $5, description = $6, status = 'pending', approve_reason = NULL, rejection_reason = NULL, version = version + 1 WHERE id = $7 AND version = $8`,
        event.Name, event.UserID, event.Category, event.Price, event.Quantity, event.Description, event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_updated", event)
}

func (r *repository) saveApprovedProduct(
    ctx context.Context,
    event domain.ProductApproved,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = 'approved', approve_reason = $1, version = version + 1 WHERE id = $2 AND version = $3`,
        string(event.Reason), event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_approved", event)
}

func (r *repository) saveAutoApprovedProduct(
    ctx context.Context,
    event domain.ProductAutoApproved,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = 'approved', approve_reason = $1, version = version + 1 WHERE id = $2 AND version = $3`,
        string(event.Reason), event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_auto_approved", event)
}

func (r *repository) saveRejectedProduct(
    ctx context.Context,
    event domain.ProductRejected,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = 'rejected', rejection_reason = $1, version = version + 1 WHERE id = $2 AND version = $3`,
        string(event.Reason), event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_rejected", event)
}

func (r *repository) saveDeletedProduct(
    ctx context.Context,
    event domain.ProductDeleted,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = 'deleted', deleted_at = NOW(), approve_reason = NULL, rejection_reason = NULL, version = version + 1 WHERE id = $1 AND version = $2`,
        event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_deleted", event)
}

func (r *repository) saveRestoredProduct(
    ctx context.Context,
    event domain.ProductRestored,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = 'pending', deleted_at = NULL, version = version + 1 WHERE id = $1 AND version = $2`,
        event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_restored", event)
}

func (r *repository) saveUpdatedPriceProduct(
    ctx context.Context,
    event domain.ProductPriceChanged,
    version int64,
) error {
    var (
        tag pgconn.CommandTag
        err error
    )
    if event.ResetToPending {
        tag, err = r.pool.Exec(ctx,
            `UPDATE product SET price = $1, status = 'pending', approve_reason = NULL, rejection_reason = NULL, version = version + 1 WHERE id = $2 AND version = $3`,
            event.Price, event.ID, version-1,
        )
    } else {
        tag, err = r.pool.Exec(ctx,
            `UPDATE product SET price = $1, version = version + 1 WHERE id = $2 AND version = $3`,
            event.Price, event.ID, version-1,
        )
    }
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_price_changed", event)
}

func (r *repository) saveUpdatedQuantityProduct(
    ctx context.Context,
    event domain.ProductQuantityChanged,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET quantity = $1, version = version + 1 WHERE id = $2 AND version = $3`,
        event.Quantity, event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_quantity_changed", event)
}

func (r *repository) saveBlockedProduct(
    ctx context.Context,
    event domain.ProductBlocked,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = 'blocked', blocked_at = NOW(), version = version + 1 WHERE id = $1 AND version = $2`,
        event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_blocked", event)
}

func (r *repository) saveUnblockedProduct(
    ctx context.Context,
    event domain.ProductUnblocked,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = 'pending', blocked_at = NULL, version = version + 1 WHERE id = $1 AND version = $2`,
        event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_unblocked", event)
}

func (r *repository) mapSaveError(err error) error {
    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) && pgErr.Code == "23505" {
        return domain.ErrProductAlreadyExists
    }

    return err
}

// mapCreateError обрабатывает ошибки вставки товара. При заданном ключе
// идемпотентности повторная вставка считается успешной (идемпотентной).
func (r *repository) mapCreateError(err error, idempotencyKey string) error {
    if idempotencyKey == "" {
        return r.mapSaveError(err)
    }

    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) && pgErr.Code == "23505" {
        return nil
    }

    return err
}

func (r *repository) LoadHistory(ctx context.Context, productID, eventType, dateFrom, dateTo string) ([]domain.HistoryEntry, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, event, payload FROM event WHERE entry_id = $1 AND ($2 = '' OR event = $2) AND ($3 = '' OR created_at >= $3::date) AND ($4 = '' OR created_at <= $4::date) ORDER BY created_at, id`,
        productID, eventType, dateFrom, dateTo,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    entries := make([]domain.HistoryEntry, 0)
    for rows.Next() {
        var (
            id        string
            eventName string
            payload   []byte
        )
        if err := rows.Scan(&id, &eventName, &payload); err != nil {
            return nil, err
        }

        entry := domain.HistoryEntry{ID: id, Event: domain.EventName(eventName)}
        switch entry.Event {
        case domain.EventProductCreated:
            var ev domain.ProductCreated
            if err := json.Unmarshal(payload, &ev); err != nil {
                return nil, err
            }
            entry.Name = ev.Name
        case domain.EventProductUpdated:
            var ev domain.ProductUpdated
            if err := json.Unmarshal(payload, &ev); err != nil {
                return nil, err
            }
            entry.Name = ev.Name
        case domain.EventProductApproved:
            var ev domain.ProductApproved
            if err := json.Unmarshal(payload, &ev); err != nil {
                return nil, err
            }
            entry.ModeratorID = ev.ModeratorID
            entry.Name = ev.Name
            entry.ApproveReason = ev.Reason
        case domain.EventProductAutoApproved:
            var ev domain.ProductAutoApproved
            if err := json.Unmarshal(payload, &ev); err != nil {
                return nil, err
            }
            entry.Name = ev.Name
            entry.ApproveReason = ev.Reason
        case domain.EventProductRejected:
            var ev domain.ProductRejected
            if err := json.Unmarshal(payload, &ev); err != nil {
                return nil, err
            }
            entry.ModeratorID = ev.ModeratorID
            entry.Name = ev.Name
            entry.RejectionReason = ev.Reason
        case domain.EventProductPriceChanged:
            var ev domain.ProductPriceChanged
            if err := json.Unmarshal(payload, &ev); err != nil {
                return nil, err
            }
            entry.ID = ""
            entry.Price = ev.Price
        case domain.EventProductQuantityChanged:
            var ev domain.ProductQuantityChanged
            if err := json.Unmarshal(payload, &ev); err != nil {
                return nil, err
            }
            entry.ID = ""
            entry.Quantity = ev.Quantity
        case domain.EventProductBlocked:
            var ev domain.ProductBlocked
            if err := json.Unmarshal(payload, &ev); err != nil {
                return nil, err
            }
            entry.Reason = ev.Reason
        case domain.EventProductDeleted:
            var ev domain.ProductDeleted
            if err := json.Unmarshal(payload, &ev); err != nil {
                return nil, err
            }
            entry.Reason = ev.Reason
        }

        entries = append(entries, entry)
    }

    return entries, rows.Err()
}

func (r *repository) PendingProducts(ctx context.Context, page, limit uint64) ([]domain.Product, error) {
    if limit == 0 {
        return r.productsByStatus(ctx, "pending")
    }

    offset := (page - 1) * limit
    rows, err := r.pool.Query(ctx,
        `SELECT id, user_id, name, category, description, price, quantity, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE status = 'pending' ORDER BY id LIMIT $1 OFFSET $2`,
        limit, offset,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return r.scanProductRows(rows)
}

func (r *repository) RejectedProducts(ctx context.Context) ([]domain.Product, error) {
    return r.productsByStatus(ctx, "rejected")
}

func (r *repository) ListProducts(ctx context.Context, filter domain.ProductFilter) ([]domain.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, user_id, name, category, description, price, quantity, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE ($1 = '' OR status = $1) AND ($2 = '' OR category = $2) AND ($4 = 0 OR (price >= $3 AND price <= $4)) AND ($5 = '' OR created_at >= $5::date) AND ($6 = '' OR created_at <= $6::date) ORDER BY `+r.productOrderBy(filter),
        filter.Status, filter.Category, filter.PriceFrom, filter.PriceTo, filter.CreatedFrom, filter.CreatedTo,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return r.scanProductRows(rows)
}

func (r *repository) ModerationStatistics(ctx context.Context, dateFrom, dateTo string) (domain.ModerationStats, error) {
    var stats domain.ModerationStats

    err := r.pool.QueryRow(ctx,
        `SELECT COUNT(*) FROM product WHERE created_at >= $1::date AND created_at <= $2::date`,
        dateFrom, dateTo,
    ).Scan(&stats.TotalCreated)
    if err != nil {
        return stats, err
    }

    err = r.pool.QueryRow(ctx,
        `SELECT COUNT(*) FROM event WHERE event = 'product_approved' AND created_at >= $1::date AND created_at <= $2::date`,
        dateFrom, dateTo,
    ).Scan(&stats.TotalApproved)
    if err != nil {
        return stats, err
    }

    err = r.pool.QueryRow(ctx,
        `SELECT COUNT(*) FROM event WHERE event = 'product_rejected' AND created_at >= $1::date AND created_at <= $2::date`,
        dateFrom, dateTo,
    ).Scan(&stats.TotalRejected)
    if err != nil {
        return stats, err
    }

    rows, err := r.pool.Query(ctx,
        `SELECT payload->>'ModeratorID',
                COUNT(*) FILTER (WHERE event = 'product_approved'),
                COUNT(*) FILTER (WHERE event = 'product_rejected')
         FROM event
         WHERE payload->>'ModeratorID' IS NOT NULL
           AND created_at >= $1::date AND created_at <= $2::date
         GROUP BY payload->>'ModeratorID'`,
        dateFrom, dateTo,
    )
    if err != nil {
        return stats, err
    }
    defer rows.Close()

    stats.ByModerator = make([]domain.ModeratorStat, 0)
    for rows.Next() {
        var stat domain.ModeratorStat
        if err := rows.Scan(&stat.ModeratorID, &stat.TotalApproved, &stat.TotalRejected); err != nil {
            return stats, err
        }
        stats.ByModerator = append(stats.ByModerator, stat)
    }

    return stats, rows.Err()
}

func (r *repository) CountPendingByUser(ctx context.Context, userID string) (uint64, error) {
    var count uint64
    err := r.pool.QueryRow(ctx,
        `SELECT COUNT(*) FROM product WHERE user_id = $1 AND status = 'pending'`,
        userID,
    ).Scan(&count)

    return count, err
}

func (r *repository) productOrderBy(filter domain.ProductFilter) string {
    column := "id"
    switch filter.SortBy {
    case "price":
        column = "price"
    case "created_at":
        column = "created_at"
    }

    order := "ASC"
    if filter.SortOrder == "desc" {
        order = "DESC"
    }

    return column + " " + order
}

func (r *repository) SearchProducts(ctx context.Context, query, searchIn string) ([]domain.Product, error) {
    where := "name ILIKE $1"
    switch searchIn {
    case "description":
        where = "description ILIKE $1"
    case "all":
        where = "(name ILIKE $1 OR description ILIKE $1)"
    }

    rows, err := r.pool.Query(ctx,
        `SELECT id, user_id, name, category, description, price, quantity, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE `+where+` ORDER BY id`,
        "%"+query+"%",
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return r.scanProductRows(rows)
}

func (r *repository) productsByStatus(ctx context.Context, status string) ([]domain.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, user_id, name, category, description, price, quantity, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE $1 = '' OR status = $1 ORDER BY id`,
        status,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return r.scanProductRows(rows)
}

func (r *repository) scanProductRows(rows pgx.Rows) ([]domain.Product, error) {
    products := make([]domain.Product, 0)
    for rows.Next() {
        var (
            id              string
            userID          string
            name            string
            category        string
            description     string
            price           uint64
            quantity        uint64
            status          domain.ProductStatus
            approveReason   domain.ProductApproveReason
            rejectionReason domain.ProductRejectionReason
            version         int64
        )
        if err := rows.Scan(&id, &userID, &name, &category, &description, &price, &quantity, &status, &approveReason, &rejectionReason, &version); err != nil {
            return nil, err
        }

        product := domain.NewProduct(id)
        product.AddAndApplyEvent(eventsdomain.NewEvent(version, domain.ProductLoaded{
            ID:              id,
            UserID:          userID,
            Name:            name,
            Category:        category,
            Description:     description,
            Price:           price,
            Quantity:        quantity,
            Status:          status,
            ApproveReason:   approveReason,
            RejectionReason: rejectionReason,
        }))
        product.CleanEventList()

        products = append(products, *product)
    }

    return products, rows.Err()
}
