package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "strings"

    "architecture-bricks/app/products/domain"
    eventdomain "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
    versiondomain "architecture-bricks/pkg/optimistic-locking/value-objects/domain"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
    pool *pgxpool.Pool
}

var _ domain.Repository = (*repository)(nil)

func newRepository(pool *pgxpool.Pool) *repository {
    return &repository{pool: pool}
}

func (r *repository) Save(ctx context.Context, product *domain.Product) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    for _, event := range product.EventList() {
        switch event.Payload().(type) {
        case domain.ProductCreated:
            if err := r.insertProduct(ctx, tx, product, event); err != nil {
                return err
            }
        case domain.ProductUpdated, domain.ProductCategoryChanged, domain.ProductDescriptionChanged, domain.ProductPriceChanged, domain.ProductQuantityChanged, domain.ProductApproved, domain.ProductAutoApproved, domain.ProductRejected, domain.ProductDeleted, domain.ProductRestored, domain.ProductBlocked, domain.ProductUnblocked:
            if err := r.updateProduct(ctx, tx, product, event); err != nil {
                return err
            }
        }

        if err := r.insertEvent(ctx, tx, product, event); err != nil {
            return err
        }
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    product.CleanEventList()

    return nil
}

func idempotencyKeyValue(product *domain.Product) *string {
    key := product.IdempotencyKey()
    if key == "" {
        return nil
    }

    return &key
}

func (r *repository) updateProduct(ctx context.Context, tx pgx.Tx, product *domain.Product, event eventdomain.Event) error {
    oldVersion := event.Version().Value() - 1

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET name = $1, category = $2, price = $3, quantity = $4, status = $5, approve_reason = $6, rejection_reason = $7, version = version + 1
        WHERE id = $8 AND version = $9`,
        product.Name().String(), product.Category().String(), product.Price().Value(), product.Quantity().Value(), string(product.Status()), approveReasonValue(product), rejectionReasonValue(product), product.ID().String(), oldVersion)
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return nil
}

func approveReasonValue(product *domain.Product) *string {
    reason := string(product.ApproveReason())
    if reason == "" {
        return nil
    }

    return &reason
}

func rejectionReasonValue(product *domain.Product) *string {
    reason := string(product.RejectionReason())
    if reason == "" {
        return nil
    }

    return &reason
}

func (r *repository) Load(ctx context.Context, productID domain.ProductID) (*domain.Product, error) {
    var name, userID, category, status, description string
    var price, quantity, lowStockThreshold uint64
    var approveReason *string
    var rejectionReason *string
    var createdAt string
    var updatedAt *string
    var idempotencyKey *string
    var version int

    err := r.pool.QueryRow(ctx, `
        SELECT name, user_id, category, price, quantity, low_stock_threshold, description, status, approve_reason, rejection_reason, created_at::text, updated_at::text, idempotency_key, version
        FROM product
        WHERE id = $1`,
        productID.String()).Scan(&name, &userID, &category, &price, &quantity, &lowStockThreshold, &description, &status, &approveReason, &rejectionReason, &createdAt, &updatedAt, &idempotencyKey, &version)
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, domain.ErrProductNotFound
    }
    if err != nil {
        return nil, err
    }

    product, err := r.buildProduct(productID.String(), name, userID, category, price, quantity, lowStockThreshold, description, status, approveReason, rejectionReason, version)
    if err != nil {
        return nil, err
    }

    updatedAtValue := ""
    if updatedAt != nil {
        updatedAtValue = *updatedAt
    }
    product.SetTimestamps(createdAt, updatedAtValue)

    if idempotencyKey != nil {
        product.SetIdempotencyKey(*idempotencyKey)
    }

    return product, nil
}

func (r *repository) List(ctx context.Context, filter domain.ListFilter) ([]*domain.Product, error) {
    return r.listByStatus(ctx, filter)
}

func (r *repository) ListPending(ctx context.Context) ([]*domain.Product, error) {
    return r.listByStatus(ctx, domain.ListFilter{Status: domain.ProductStatusPending})
}

func (r *repository) ListRejected(ctx context.Context) ([]*domain.Product, error) {
    return r.listByStatus(ctx, domain.ListFilter{Status: domain.ProductStatusRejected})
}

func (r *repository) Search(ctx context.Context, query, searchIn string) ([]*domain.Product, error) {
    where := `name ILIKE '%' || $1 || '%'`
    switch searchIn {
    case "description":
        where = `description ILIKE '%' || $1 || '%'`
    case "all":
        where = `(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')`
    }

    rows, err := r.pool.Query(ctx, `
        SELECT id, name, user_id, category, price, quantity, low_stock_threshold, description, status, approve_reason, rejection_reason, version
        FROM product
        WHERE `+where,
        query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []*domain.Product
    for rows.Next() {
        var id, name, userID, category, rowStatus, description string
        var price, quantity, lowStockThreshold uint64
        var approveReason *string
        var rejectionReason *string
        var version int

        if err := rows.Scan(&id, &name, &userID, &category, &price, &quantity, &lowStockThreshold, &description, &rowStatus, &approveReason, &rejectionReason, &version); err != nil {
            return nil, err
        }

        product, err := r.buildProduct(id, name, userID, category, price, quantity, lowStockThreshold, description, rowStatus, approveReason, rejectionReason, version)
        if err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *repository) listByStatus(ctx context.Context, filter domain.ListFilter) ([]*domain.Product, error) {
    query := `
        SELECT id, name, user_id, category, price, quantity, low_stock_threshold, description, status, approve_reason, rejection_reason, version
        FROM product`
    args := []interface{}{}
    conditions := []string{}
    argIndex := 1
    if filter.Status != "" {
        conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
        args = append(args, string(filter.Status))
        argIndex++
    }
    if filter.Category != "" {
        conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
        args = append(args, filter.Category)
        argIndex++
    }
    if filter.PriceFrom > 0 {
        conditions = append(conditions, fmt.Sprintf("price >= $%d", argIndex))
        args = append(args, filter.PriceFrom)
        argIndex++
    }
    if filter.PriceTo > 0 {
        conditions = append(conditions, fmt.Sprintf("price <= $%d", argIndex))
        args = append(args, filter.PriceTo)
        argIndex++
    }
    if filter.CreatedFrom != "" {
        conditions = append(conditions, fmt.Sprintf("created_at >= $%d::timestamptz", argIndex))
        args = append(args, filter.CreatedFrom)
        argIndex++
    }
    if filter.CreatedTo != "" {
        conditions = append(conditions, fmt.Sprintf("created_at <= $%d::timestamptz", argIndex))
        args = append(args, filter.CreatedTo)
        argIndex++
    }
    if len(conditions) > 0 {
        query += ` WHERE ` + strings.Join(conditions, ` AND `)
    }

    if filter.SortBy == "price" {
        order := "ASC"
        if filter.SortOrder == "desc" {
            order = "DESC"
        }
        query += ` ORDER BY price ` + order
    }

    if filter.SortBy == "created_at" {
        order := "DESC"
        if filter.SortOrder == "asc" {
            order = "ASC"
        }
        query += ` ORDER BY created_at ` + order
    }

    if filter.Limit > 0 {
        offset := uint64(0)
        if filter.Page > 1 {
            offset = (filter.Page - 1) * filter.Limit
        }
        query += fmt.Sprintf(` LIMIT %d OFFSET %d`, filter.Limit, offset)
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []*domain.Product
    for rows.Next() {
        var id, name, userID, category, rowStatus, description string
        var price, quantity, lowStockThreshold uint64
        var approveReason *string
        var rejectionReason *string
        var version int

        if err := rows.Scan(&id, &name, &userID, &category, &price, &quantity, &lowStockThreshold, &description, &rowStatus, &approveReason, &rejectionReason, &version); err != nil {
            return nil, err
        }

        product, err := r.buildProduct(id, name, userID, category, price, quantity, lowStockThreshold, description, rowStatus, approveReason, rejectionReason, version)
        if err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *repository) buildProduct(id, name, userID, category string, price, quantity, lowStockThreshold uint64, description, status string, approveReason, rejectionReason *string, version int) (*domain.Product, error) {
    productID, err := domain.NewProductID(id)
    if err != nil {
        return nil, err
    }

    product := domain.NewProduct(productID)

    ver, err := versiondomain.NewVersion(version)
    if err != nil {
        return nil, err
    }

    domainName, err := domain.NewName(name)
    if err != nil {
        return nil, err
    }

    domainUserID, err := domain.NewUserID(userID)
    if err != nil {
        return nil, err
    }

    domainCategory, err := domain.NewCategory(category)
    if err != nil {
        return nil, err
    }

    domainPrice, err := domain.NewPrice(price)
    if err != nil {
        return nil, err
    }

    domainQuantity, err := domain.NewQuantity(quantity)
    if err != nil {
        return nil, err
    }

    domainLowStockThreshold, err := domain.NewLowStockThreshold(lowStockThreshold)
    if err != nil {
        return nil, err
    }

    domainDescription, err := domain.NewDescription(description)
    if err != nil {
        return nil, err
    }

    product.AddAndApplyEvent(eventdomain.NewEvent(ver, domain.ProductCreated{Name: domainName, UserID: domainUserID, Category: domainCategory, Price: domainPrice, Quantity: domainQuantity, LowStockThreshold: domainLowStockThreshold, Description: domainDescription}))

    if approveReason != nil {
        reason, err := domain.NewApproveReason(*approveReason)
        if err != nil {
            return nil, err
        }

        product.AddAndApplyEvent(eventdomain.NewEvent(ver, domain.ProductApproved{Name: domainName, Reason: reason}))
    }

    if rejectionReason != nil {
        reason, err := domain.NewRejectionReason(*rejectionReason)
        if err != nil {
            return nil, err
        }

        product.AddAndApplyEvent(eventdomain.NewEvent(ver, domain.ProductRejected{Name: domainName, Reason: reason}))
    }

    if domain.ProductStatus(status) == domain.ProductStatusDeleted {
        product.AddAndApplyEvent(eventdomain.NewEvent(ver, domain.ProductDeleted{}))
    }

    if domain.ProductStatus(status) == domain.ProductStatusBlocked {
        product.AddAndApplyEvent(eventdomain.NewEvent(ver, domain.ProductBlocked{}))
    }

    product.CleanEventList()

    return product, nil
}

func (r *repository) insertProduct(ctx context.Context, tx pgx.Tx, product *domain.Product, event eventdomain.Event) error {
    _, err := tx.Exec(ctx, `
        INSERT INTO product (id, name, user_id, category, price, quantity, low_stock_threshold, description, status, version, created_at, updated_at, idempotency_key)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending', $9, NOW(), NOW(), $10)`,
        product.ID().String(), product.Name().String(), product.UserID().String(), product.Category().String(), product.Price().Value(), product.Quantity().Value(), product.LowStockThreshold().Value(), product.Description().String(), event.Version().Value(), idempotencyKeyValue(product))
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return domain.ErrProductAlreadyExists
        }

        return err
    }

    return nil
}

func (r *repository) insertEvent(ctx context.Context, tx pgx.Tx, product *domain.Product, event eventdomain.Event) error {
    payload, err := json.Marshal(event.Payload())
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload, created_at)
        VALUES ($1, $2, $3, $4, clock_timestamp())`,
        uuid.NewString(), product.ID().String(), eventName(event), payload)
    if err != nil {
        return err
    }

    return nil
}

func (r *repository) ModerationStats(ctx context.Context, dateFrom, dateTo string) (domain.ModerationStats, error) {
    var totalCreated, totalApproved, totalRejected uint64

    err := r.pool.QueryRow(ctx, `
        SELECT
            COUNT(*) FILTER (WHERE event = 'product_created'),
            COUNT(*) FILTER (WHERE event = 'product_approved'),
            COUNT(*) FILTER (WHERE event = 'product_rejected')
        FROM event
        WHERE created_at >= $1::timestamptz AND created_at <= $2::timestamptz`,
        dateFrom, dateTo).Scan(&totalCreated, &totalApproved, &totalRejected)
    if err != nil {
        return domain.ModerationStats{}, err
    }

    return domain.ModerationStats{
        PeriodStart:   dateFrom,
        PeriodEnd:     dateTo,
        TotalCreated:  totalCreated,
        TotalApproved: totalApproved,
        TotalRejected: totalRejected,
        ByModerator:   r.moderatorBreakdown(ctx, dateFrom, dateTo),
    }, nil
}

func (r *repository) moderatorBreakdown(ctx context.Context, dateFrom, dateTo string) []domain.ModeratorStat {
    rows, err := r.pool.Query(ctx, `
        SELECT payload->>'ModeratorID' AS moderator_id,
               COUNT(*) FILTER (WHERE event = 'product_approved') AS approved,
               COUNT(*) FILTER (WHERE event = 'product_rejected') AS rejected
        FROM event
        WHERE created_at >= $1::timestamptz AND created_at <= $2::timestamptz
          AND event IN ('product_approved', 'product_rejected')
        GROUP BY payload->>'ModeratorID'`,
        dateFrom, dateTo)
    if err != nil {
        return nil
    }
    defer rows.Close()

    var stats []domain.ModeratorStat
    for rows.Next() {
        var moderatorID string
        var approved, rejected uint64
        if err := rows.Scan(&moderatorID, &approved, &rejected); err != nil {
            continue
        }

        stats = append(stats, domain.ModeratorStat{
            ModeratorID:    moderatorID,
            TotalApproved:  approved,
            TotalRejected:  rejected,
            AvgTimeSeconds: 0,
        })
    }

    return stats
}

func eventName(event eventdomain.Event) string {
    switch event.Payload().(type) {
    case domain.ProductCreated:
        return "product_created"
    case domain.ProductUpdated:
        return "product_updated"
    case domain.ProductCategoryChanged:
        return "product_category_changed"
    case domain.ProductDescriptionChanged:
        return "product_description_changed"
    case domain.ProductPriceChanged:
        return "product_price_changed"
    case domain.ProductQuantityChanged:
        return "product_quantity_changed"
    case domain.ProductApproved:
        return "product_approved"
    case domain.ProductAutoApproved:
        return "product_auto_approved"
    case domain.ProductRejected:
        return "product_rejected"
    case domain.ProductDeleted:
        return "product_deleted"
    case domain.ProductRestored:
        return "product_restored"
    case domain.ProductBlocked:
        return "product_blocked"
    case domain.ProductUnblocked:
        return "product_unblocked"
    default:
        return "unknown"
    }
}

func (r *repository) History(ctx context.Context, productID domain.ProductID, eventType, dateFrom, dateTo string) ([]domain.HistoryRecord, error) {
    query := `
        SELECT id, event, payload
        FROM event
        WHERE entry_id = $1`
    args := []interface{}{productID.String()}
    argIndex := 2
    if eventType != "" {
        query += fmt.Sprintf(` AND event = $%d`, argIndex)
        args = append(args, eventType)
        argIndex++
    }
    if dateFrom != "" {
        query += fmt.Sprintf(` AND created_at >= $%d::timestamptz`, argIndex)
        args = append(args, dateFrom)
        argIndex++
    }
    if dateTo != "" {
        query += fmt.Sprintf(` AND created_at <= $%d::timestamptz`, argIndex)
        args = append(args, dateTo)
        argIndex++
    }
    query += ` ORDER BY created_at, id`

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var records []domain.HistoryRecord
    for rows.Next() {
        var eventID string
        var eventName string
        var payload []byte
        if err := rows.Scan(&eventID, &eventName, &payload); err != nil {
            return nil, err
        }

        record, err := r.mapHistoryRecord(eventID, eventName, payload)
        if err != nil {
            return nil, err
        }

        records = append(records, record)
    }

    return records, rows.Err()
}

func (r *repository) mapHistoryRecord(eventID string, eventName string, payload []byte) (domain.HistoryRecord, error) {
    record := domain.HistoryRecord{ID: eventID, Event: eventName}

    switch eventName {
    case "product_created":
        var data struct {
            Name string
        }
        if err := json.Unmarshal(payload, &data); err != nil {
            return record, err
        }

        record.Name, _ = domain.NewName(data.Name)
    case "product_updated":
        var data struct {
            Name string
        }
        if err := json.Unmarshal(payload, &data); err != nil {
            return record, err
        }

        record.Name, _ = domain.NewName(data.Name)
    case "product_approved":
        var data struct {
            Name        string
            ModeratorID string
            Reason      string
        }
        if err := json.Unmarshal(payload, &data); err != nil {
            return record, err
        }

        record.Name, _ = domain.NewName(data.Name)
        record.ModeratorID, _ = domain.NewModeratorID(data.ModeratorID)
        record.ApproveReason, _ = domain.NewApproveReason(data.Reason)
    case "product_rejected":
        var data struct {
            Name        string
            ModeratorID string
            Reason      string
        }
        if err := json.Unmarshal(payload, &data); err != nil {
            return record, err
        }

        record.Name, _ = domain.NewName(data.Name)
        record.ModeratorID, _ = domain.NewModeratorID(data.ModeratorID)
        record.RejectionReason, _ = domain.NewRejectionReason(data.Reason)
    case "product_auto_approved":
        var data struct {
            Name   string
            Reason string
        }
        if err := json.Unmarshal(payload, &data); err != nil {
            return record, err
        }

        record.Name, _ = domain.NewName(data.Name)
        record.ApproveReason, _ = domain.NewApproveReason(data.Reason)
    case "product_quantity_changed":
        var data struct {
            Quantity uint64
        }
        if err := json.Unmarshal(payload, &data); err != nil {
            return record, err
        }

        record.Quantity, _ = domain.NewQuantity(data.Quantity)
    case "product_price_changed":
        var data struct {
            Price uint64
        }
        if err := json.Unmarshal(payload, &data); err != nil {
            return record, err
        }

        record.Price, _ = domain.NewPrice(data.Price)
    case "product_blocked":
        var data struct {
            Reason string
        }
        if err := json.Unmarshal(payload, &data); err != nil {
            return record, err
        }

        record.Reason = data.Reason
    case "product_deleted":
        var data struct {
            Reason string
        }
        if err := json.Unmarshal(payload, &data); err != nil {
            return record, err
        }

        record.Reason = data.Reason
    }

    return record, nil
}
