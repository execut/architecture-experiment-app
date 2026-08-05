package products

import (
    "context"
    "errors"
    "fmt"
    "strings"
    "time"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

const pgUniqueViolationCode = "23505"

type ProductRepository struct {
    pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
    return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, productID, userID uuid.UUID, name string, category string, price uint64, quantity uint64, description string, idempotencyKey string, autoApprove bool, autoReject bool) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    status := "pending"
    approveReason := ""
    rejectionReason := ""
    if autoApprove {
        status = "approved"
        approveReason = string(contract.ProductApproveReasonAuto)
    }
    if autoReject {
        status = "rejected"
        rejectionReason = string(contract.ProductRejectionReasonAuto)
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO product (id, user_id, name, status, approve_reason, rejection_reason, category, price, quantity, description, updated_at, idempotency_key)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW(), NULLIF($11, ''))
    `, productID, userID, name, status, approveReason, rejectionReason, category, price, quantity, description, idempotencyKey)
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode {
            if idempotencyKey != "" {
                var exists bool
                checkErr := r.pool.QueryRow(ctx, `
                    SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)
                `, idempotencyKey).Scan(&exists)
                if checkErr == nil && exists {
                    return nil
                }
            }

            return contract.ErrProductAlreadyExists
        }

        return err
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductCreated), map[string]any{"name": name})
    if err != nil {
        return err
    }

    if autoApprove {
        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload)
            VALUES ($1, $2, $3, $4)
        `, uuid.New(), productID, string(contract.EventProductAutoApproved), map[string]any{
            "name":           name,
            "approve_reason": string(contract.ProductApproveReasonAuto),
        })
        if err != nil {
            return err
        }
    }

    if autoReject {
        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload)
            VALUES ($1, $2, $3, $4)
        `, uuid.New(), productID, string(contract.EventProductRejected), map[string]any{
            "name":             name,
            "rejection_reason": string(contract.ProductRejectionReasonAuto),
        })
        if err != nil {
            return err
        }
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) ProductHistory(ctx context.Context, productID uuid.UUID, eventType contract.ProductEvent, dateFrom string, dateTo string) ([]contract.ProductHistoryRow, error) {
    query := `
        SELECT id, event, payload
        FROM event
        WHERE entry_id = $1
    `
    args := []any{productID}
    placeholder := 2
    if eventType != "" {
        query += " AND event = $2"
        args = append(args, string(eventType))
        placeholder = 3
    }
    if dateFrom != "" {
        query += fmt.Sprintf(" AND created_at::date >= $%d::date", placeholder)
        args = append(args, dateFrom)
        placeholder++
    }
    if dateTo != "" {
        query += fmt.Sprintf(" AND created_at::date <= $%d::date", placeholder)
        args = append(args, dateTo)
    }
    query += " ORDER BY created_at"

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    history := make([]contract.ProductHistoryRow, 0)
    for rows.Next() {
        var row contract.ProductHistoryRow
        var event string
        var payload map[string]any

        if err := rows.Scan(&row.ID, &event, &payload); err != nil {
            return nil, err
        }

        row.Event = contract.ProductEvent(event)
        if name, ok := payload["name"].(string); ok {
            row.Name = name
        }
        if moderatorID, ok := payload["moderator_id"].(string); ok {
            row.ModeratorID = moderatorID
        }
        if approveReason, ok := payload["approve_reason"].(string); ok {
            row.ApproveReason = contract.ProductApproveReason(approveReason)
        }
        if rejectionReason, ok := payload["rejection_reason"].(string); ok {
            row.RejectionReason = contract.ProductRejectionReason(rejectionReason)
        }
        if price, ok := payload["price"].(float64); ok {
            row.Price = uint64(price)
        }
        if quantity, ok := payload["quantity"].(float64); ok {
            row.Quantity = uint64(quantity)
        }
        if reason, ok := payload["reason"].(string); ok {
            row.Reason = reason
        }
        if row.Event == contract.EventProductPriceChanged || row.Event == contract.EventProductQuantityChanged {
            row.ID = ""
        }

        history = append(history, row)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return history, nil
}

func (r *ProductRepository) ListPending(ctx context.Context, page uint64, limit uint64) ([]contract.Product, error) {
    return r.listByStatus(ctx, "pending", page, limit)
}

func (r *ProductRepository) CountPendingByUser(ctx context.Context, userID uuid.UUID) (uint64, error) {
    var count uint64

    err := r.pool.QueryRow(ctx, `
        SELECT COUNT(*)
        FROM product
        WHERE user_id = $1 AND status = 'pending'
    `, userID).Scan(&count)
    if err != nil {
        return 0, err
    }

    return count, nil
}

func (r *ProductRepository) ListRejected(ctx context.Context) ([]contract.Product, error) {
    return r.listByStatus(ctx, "rejected", 0, 0)
}

func (r *ProductRepository) List(ctx context.Context, status string, category string, priceFrom uint64, priceTo uint64, createdFrom string, createdTo string, sortBy string, sortOrder string) ([]contract.Product, error) {
    query := `
        SELECT id,
               user_id,
               name,
               status,
               COALESCE(approve_reason, ''),
               COALESCE(rejection_reason, ''),
               category,
               price,
               quantity,
               low_stock_threshold,
               description
        FROM product
        WHERE ($1 = '' OR status = $1)
          AND ($2 = '' OR category = $2)
          AND ($3 = 0 OR price >= $3)
          AND ($4 = 0 OR price <= $4)
          AND ($5 = '' OR created_at::date >= $5::date)
          AND ($6 = '' OR created_at::date <= $6::date)
    `
    switch sortBy {
    case "price":
        query += " ORDER BY price"
    case "created_at":
        query += " ORDER BY created_at"
    }
    if strings.Contains(query, "ORDER BY") {
        if strings.EqualFold(sortOrder, "desc") {
            query += " DESC"
        } else {
            query += " ASC"
        }
    }

    rows, err := r.pool.Query(ctx, query, status, category, priceFrom, priceTo, createdFrom, createdTo)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]contract.Product, 0)
    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(
            &product.ID,
            &product.UserID,
            &product.Name,
            &product.Status,
            &product.ApproveReason,
            &product.RejectionReason,
            &product.Category,
            &product.Price,
            &product.Quantity,
            &product.LowStockThreshold,
            &product.Description,
        ); err != nil {
            return nil, err
        }

        products = append(products, product)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *ProductRepository) Search(ctx context.Context, query string, searchIn string) ([]contract.Product, error) {
    whereClause := "name ILIKE '%' || $1 || '%'"
    switch searchIn {
    case "description":
        whereClause = "description ILIKE '%' || $1 || '%'"
    case "all":
        whereClause = "(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')"
    }

    rows, err := r.pool.Query(ctx, `
        SELECT id,
               user_id,
               name,
               status,
               COALESCE(approve_reason, ''),
               COALESCE(rejection_reason, ''),
               category,
               price,
               quantity,
               low_stock_threshold,
               description
        FROM product
        WHERE `+whereClause+`
    `, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]contract.Product, 0)
    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(
            &product.ID,
            &product.UserID,
            &product.Name,
            &product.Status,
            &product.ApproveReason,
            &product.RejectionReason,
            &product.Category,
            &product.Price,
            &product.Quantity,
            &product.LowStockThreshold,
            &product.Description,
        ); err != nil {
            return nil, err
        }

        products = append(products, product)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *ProductRepository) listByStatus(ctx context.Context, status string, page uint64, limit uint64) ([]contract.Product, error) {
    query := `
        SELECT id,
               user_id,
               name,
               status,
               COALESCE(approve_reason, ''),
               COALESCE(rejection_reason, ''),
               category,
               price,
               quantity,
               low_stock_threshold,
               description
        FROM product
        WHERE status = $1
    `
    args := []any{status}
    if limit > 0 {
        query += " LIMIT $2 OFFSET $3"
        args = append(args, limit, (page-1)*limit)
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]contract.Product, 0)
    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(
            &product.ID,
            &product.UserID,
            &product.Name,
            &product.Status,
            &product.ApproveReason,
            &product.RejectionReason,
            &product.Category,
            &product.Price,
            &product.Quantity,
            &product.LowStockThreshold,
            &product.Description,
        ); err != nil {
            return nil, err
        }

        products = append(products, product)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *ProductRepository) Restore(ctx context.Context, productID uuid.UUID, name string, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = 'pending',
            deleted_at = NULL,
            version = version + 1,
            updated_at = NOW()
        WHERE id = $1 AND version = $2
    `, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductRestored), map[string]any{"name": name})
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) Delete(ctx context.Context, productID uuid.UUID, name string, reason string, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = 'deleted',
            deleted_at = NOW(),
            version = version + 1,
            updated_at = NOW()
        WHERE id = $1 AND version = $2
    `, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductDeleted), map[string]any{"name": name, "reason": reason})
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) ModerationStats(ctx context.Context, dateFrom string, dateTo string) (contract.ModerationStats, error) {
    var stats contract.ModerationStats

    err := r.pool.QueryRow(ctx, `
        SELECT
            COUNT(*) FILTER (WHERE event = 'product_created'),
            COUNT(*) FILTER (WHERE event = 'product_approved'),
            COUNT(*) FILTER (WHERE event = 'product_rejected')
        FROM event
        WHERE created_at::date BETWEEN $1::date AND $2::date
    `, dateFrom, dateTo).Scan(&stats.TotalCreated, &stats.TotalApproved, &stats.TotalRejected)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    stats.PeriodStart = dateFrom
    stats.PeriodEnd = dateTo

    rows, err := r.pool.Query(ctx, `
        SELECT payload->>'moderator_id',
               COUNT(*) FILTER (WHERE event = 'product_approved'),
               COUNT(*) FILTER (WHERE event = 'product_rejected')
        FROM event
        WHERE created_at::date BETWEEN $1::date AND $2::date
          AND payload->>'moderator_id' IS NOT NULL
          AND event IN ('product_approved', 'product_rejected')
        GROUP BY payload->>'moderator_id'
    `, dateFrom, dateTo)
    if err != nil {
        return contract.ModerationStats{}, err
    }
    defer rows.Close()

    for rows.Next() {
        var stat contract.ModeratorStat

        if err := rows.Scan(&stat.ModeratorID, &stat.TotalApproved, &stat.TotalRejected); err != nil {
            return contract.ModerationStats{}, err
        }

        stats.ByModerator = append(stats.ByModerator, stat)
    }
    if err := rows.Err(); err != nil {
        return contract.ModerationStats{}, err
    }

    return stats, nil
}

func (r *ProductRepository) UpdatePrice(ctx context.Context, productID uuid.UUID, price uint64, version int, resetModeration bool) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    setClauses := `SET price = $1,
        version = version + 1,
        updated_at = NOW()`
    if resetModeration {
        setClauses += `,
        status = 'pending',
        approve_reason = '',
        rejection_reason = ''`
    }

    query := `UPDATE product ` + setClauses + ` WHERE id = $2 AND version = $3`

    tag, err := tx.Exec(ctx, query, price, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductPriceChanged), map[string]any{"price": price})
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) UpdateQuantity(ctx context.Context, productID uuid.UUID, quantity uint64, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET quantity = $1, version = version + 1, updated_at = NOW()
        WHERE id = $2 AND version = $3
    `, quantity, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductQuantityChanged), map[string]any{"quantity": quantity})
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) Block(ctx context.Context, productID uuid.UUID, name string, reason string, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = 'blocked',
            blocked_at = NOW(),
            version = version + 1,
            updated_at = NOW()
        WHERE id = $1 AND version = $2
    `, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductBlocked), map[string]any{"name": name, "reason": reason})
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) Unblock(ctx context.Context, productID uuid.UUID, name string, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = 'pending',
            blocked_at = NULL,
            version = version + 1,
            updated_at = NOW()
        WHERE id = $1 AND version = $2
    `, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductUnblocked), map[string]any{"name": name})
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) Get(ctx context.Context, productID uuid.UUID) (contract.Product, error) {
    product, _, err := r.GetWithVersion(ctx, productID)

    return product, err
}

func (r *ProductRepository) GetWithTimestamps(ctx context.Context, productID uuid.UUID) (contract.Product, error) {
    var product contract.Product
    var createdAt time.Time
    var updatedAt *time.Time

    err := r.pool.QueryRow(ctx, `
        SELECT id,
               user_id,
               name,
               status,
               COALESCE(approve_reason, ''),
               COALESCE(rejection_reason, ''),
               category,
               price,
               quantity,
               low_stock_threshold,
               description,
               created_at,
               updated_at
        FROM product
        WHERE id = $1
    `, productID).Scan(
        &product.ID,
        &product.UserID,
        &product.Name,
        &product.Status,
        &product.ApproveReason,
        &product.RejectionReason,
        &product.Category,
        &product.Price,
        &product.Quantity,
        &product.LowStockThreshold,
        &product.Description,
        &createdAt,
        &updatedAt,
    )
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.Product{}, contract.ErrProductNotFound
    }
    if err != nil {
        return contract.Product{}, err
    }

    product.CreatedAt = createdAt.Format(time.RFC3339)
    if updatedAt != nil {
        product.UpdatedAt = updatedAt.Format(time.RFC3339)
    }

    return product, nil
}

func (r *ProductRepository) GetWithVersion(ctx context.Context, productID uuid.UUID) (contract.Product, int, error) {
    var product contract.Product
    var version int

    err := r.pool.QueryRow(ctx, `
        SELECT id,
               user_id,
               name,
               status,
               COALESCE(approve_reason, ''),
               COALESCE(rejection_reason, ''),
               category,
               price,
               quantity,
               low_stock_threshold,
               description,
               version
        FROM product
        WHERE id = $1
    `, productID).Scan(
        &product.ID,
        &product.UserID,
        &product.Name,
        &product.Status,
        &product.ApproveReason,
        &product.RejectionReason,
        &product.Category,
        &product.Price,
        &product.Quantity,
        &product.LowStockThreshold,
        &product.Description,
        &version,
    )
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.Product{}, 0, contract.ErrProductNotFound
    }
    if err != nil {
        return contract.Product{}, 0, err
    }

    return product, version, nil
}

func (r *ProductRepository) Update(ctx context.Context, productID uuid.UUID, name string, category *string, price *uint64, quantity *uint64, description *string, version int, resetModeration bool, autoReject bool) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    setClauses := `SET name = $1,
        category = COALESCE($2, category),
        price = COALESCE($3, price),
        quantity = COALESCE($4, quantity),
        description = COALESCE($5, description),
        version = version + 1,
        updated_at = NOW()`
    if autoReject {
        setClauses += `,
        status = 'rejected',
        rejection_reason = 'Auto',
        approve_reason = ''`
    } else if resetModeration {
        setClauses += `,
        status = 'pending',
        approve_reason = '',
        rejection_reason = ''`
    }

    query := `UPDATE product ` + setClauses + ` WHERE id = $6 AND version = $7`

    tag, err := tx.Exec(ctx, query, name, category, price, quantity, description, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductUpdated), map[string]any{"name": name})
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) Approve(ctx context.Context, productID uuid.UUID, moderatorID uuid.UUID, name string, reason string, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = 'approved',
            approve_reason = $1,
            version = version + 1,
            updated_at = NOW()
        WHERE id = $2 AND version = $3
    `, reason, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductApproved), map[string]any{
        "name":           name,
        "approve_reason": reason,
        "moderator_id":   moderatorID,
    })
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) Reject(ctx context.Context, productID uuid.UUID, moderatorID uuid.UUID, name string, reason string, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = 'rejected',
            rejection_reason = $1,
            version = version + 1,
            updated_at = NOW()
        WHERE id = $2 AND version = $3
    `, reason, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductRejected), map[string]any{
        "name":             name,
        "rejection_reason": reason,
        "moderator_id":     moderatorID,
    })
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}
