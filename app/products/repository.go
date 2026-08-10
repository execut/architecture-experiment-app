package products

import (
    "context"
    "errors"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ ProductRepository = (*productRepository)(nil)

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

func (r *productRepository) Create(
    ctx context.Context,
    productID, userID, name, category, description, idempotencyKey string,
    price, quantity uint64,
    version int,
    status contract.ProductStatus,
    approveReason contract.ProductApproveReason,
    rejectionReason contract.ProductRejectionReason,
) error {
    _, err := r.pool.Exec(ctx,
        `INSERT INTO product (id, user_id, name, category, description, idempotency_key,
            price, quantity, status, approve_reason, rejection_reason, version, updated_at)
         VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''),
            $7, $8, $9, NULLIF($10, ''), NULLIF($11, ''), $12, NOW())`,
        productID, userID, name, category, description, idempotencyKey,
        price, quantity, status, approveReason, rejectionReason, version,
    )
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            if idempotencyKey != "" {
                var existingKey string

                if qErr := r.pool.QueryRow(ctx,
                    `SELECT COALESCE(idempotency_key, '') FROM product WHERE id = $1`,
                    productID,
                ).Scan(&existingKey); qErr == nil && existingKey == idempotencyKey {
                    return nil
                }
            }

            return contract.ErrProductAlreadyExists
        }

        return err
    }

    return nil
}

func (r *productRepository) SaveEvent(
    ctx context.Context,
    entryID string,
    eventType contract.ProductEvent,
    payload map[string]any,
) error {
    _, err := r.pool.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload, created_at) VALUES ($1, $2, $3, $4, clock_timestamp())`,
        uuid.NewString(), entryID, string(eventType), payload,
    )

    return err
}

func (r *productRepository) ModerationStatistics(
    ctx context.Context,
    dateFrom, dateTo string,
) (contract.ModerationStats, error) {
    stats := contract.ModerationStats{
        PeriodStart: dateFrom,
        PeriodEnd:   dateTo,
    }

    var created, approved, rejected int

    err := r.pool.QueryRow(ctx,
        `SELECT count(*) FROM event
         WHERE event = $1 AND created_at::date BETWEEN $2::date AND $3::date`,
        contract.EventProductCreated, dateFrom, dateTo,
    ).Scan(&created)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    err = r.pool.QueryRow(ctx,
        `SELECT count(*) FROM event
         WHERE event IN ($1, $2) AND created_at::date BETWEEN $3::date AND $4::date`,
        contract.EventProductApproved, contract.EventProductAutoApproved, dateFrom, dateTo,
    ).Scan(&approved)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    err = r.pool.QueryRow(ctx,
        `SELECT count(*) FROM event
         WHERE event = $1 AND created_at::date BETWEEN $2::date AND $3::date`,
        contract.EventProductRejected, dateFrom, dateTo,
    ).Scan(&rejected)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    stats.TotalCreated = uint64(created)
    stats.TotalApproved = uint64(approved)
    stats.TotalRejected = uint64(rejected)

    rows, err := r.pool.Query(ctx,
        `SELECT payload->>'moderator_id' AS moderator_id,
            count(*) FILTER (WHERE event = $1) AS approved,
            count(*) FILTER (WHERE event = $2) AS rejected
         FROM event
         WHERE created_at::date BETWEEN $3::date AND $4::date AND payload ? 'moderator_id'
         GROUP BY payload->>'moderator_id'`,
        contract.EventProductApproved, contract.EventProductRejected, dateFrom, dateTo,
    )
    if err != nil {
        return contract.ModerationStats{}, err
    }
    defer rows.Close()

    var byModerator []contract.ModeratorStat

    for rows.Next() {
        var moderatorID string
        var approvedCount, rejectedCount int

        if err := rows.Scan(&moderatorID, &approvedCount, &rejectedCount); err != nil {
            return contract.ModerationStats{}, err
        }

        byModerator = append(byModerator, contract.ModeratorStat{
            ModeratorID:   moderatorID,
            TotalApproved: uint64(approvedCount),
            TotalRejected: uint64(rejectedCount),
        })
    }

    if err := rows.Err(); err != nil {
        return contract.ModerationStats{}, err
    }

    stats.ByModerator = byModerator

    return stats, nil
}

func (r *productRepository) RejectionCount(ctx context.Context, productID string) (int, error) {
    var count int

    err := r.pool.QueryRow(ctx,
        `SELECT count(*) FROM event WHERE entry_id = $1 AND event = $2`,
        productID, contract.EventProductRejected,
    ).Scan(&count)

    return count, err
}

func (r *productRepository) ListEvents(
    ctx context.Context,
    entryID string,
    eventType contract.ProductEvent,
    dateFrom, dateTo string,
) ([]contract.ProductHistoryRow, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, event, payload FROM event
         WHERE entry_id = $1 AND ($2 = '' OR event = $2)
           AND ($3 = '' OR created_at::date >= $3::date)
           AND ($4 = '' OR created_at::date <= $4::date)
         ORDER BY created_at, id`,
        entryID, string(eventType), dateFrom, dateTo,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var history []contract.ProductHistoryRow

    for rows.Next() {
        var row contract.ProductHistoryRow
        var eventID string
        var event string
        var payload map[string]any

        if err := rows.Scan(&eventID, &event, &payload); err != nil {
            return nil, err
        }

        row.Event = contract.ProductEvent(event)
        switch contract.ProductEvent(event) {
        case contract.EventProductQuantityChanged, contract.EventProductPriceChanged:
            // изменение количества/цены не является событием модерации
        default:
            row.ID = eventID
        }

        if name, ok := payload["name"].(string); ok {
            row.Name = name
        }

        if moderatorID, ok := payload["moderator_id"].(string); ok {
            row.ModeratorID = moderatorID
        }

        if reason, ok := payload["approve_reason"].(string); ok {
            row.ApproveReason = contract.ProductApproveReason(reason)
        }

        if reason, ok := payload["rejection_reason"].(string); ok {
            row.RejectionReason = contract.ProductRejectionReason(reason)
        }

        if quantity, ok := payload["quantity"].(float64); ok {
            row.Quantity = uint64(quantity)
        }

        if price, ok := payload["price"].(float64); ok {
            row.Price = uint64(price)
        }

        if reason, ok := payload["reason"].(string); ok {
            row.Reason = reason
        }

        history = append(history, row)
    }

    return history, rows.Err()
}

func (r *productRepository) Get(ctx context.Context, productID string) (contract.Product, int, error) {
    var product contract.Product
    var version int

    err := r.pool.QueryRow(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''),
            COALESCE(category, ''), price, quantity, COALESCE(description, ''),
            COALESCE(created_at::text, ''), COALESCE(updated_at::text, ''), version
         FROM product WHERE id = $1`,
        productID,
    ).Scan(&product.ID, &product.Name, &product.UserID, &product.Status,
        &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity,
        &product.Description, &product.CreatedAt, &product.UpdatedAt, &version)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, 0, contract.ErrProductNotFound
        }

        return contract.Product{}, 0, err
    }

    return product, version, nil
}

func (r *productRepository) ListByStatus(ctx context.Context, status contract.ProductStatus) ([]contract.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''),
            COALESCE(category, ''), price, quantity
         FROM product WHERE status = $1`,
        string(status),
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status,
            &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *productRepository) ListByStatusPaginated(
    ctx context.Context,
    status contract.ProductStatus,
    page, limit uint64,
) ([]contract.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''),
            COALESCE(category, ''), price, quantity
         FROM product WHERE status = $1 ORDER BY created_at LIMIT $2 OFFSET $3`,
        string(status), limit, (page-1)*limit,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status,
            &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *productRepository) ListByCategory(ctx context.Context, category string) ([]contract.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''),
            COALESCE(category, ''), price, quantity
         FROM product WHERE category = $1`,
        category,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status,
            &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *productRepository) ListByCreatedRange(ctx context.Context, from, to string) ([]contract.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''),
            COALESCE(category, ''), price, quantity
         FROM product WHERE created_at::date BETWEEN $1::date AND $2::date`,
        from, to,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status,
            &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *productRepository) ListByPriceRange(ctx context.Context, from, to uint64) ([]contract.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''),
            COALESCE(category, ''), price, quantity
         FROM product WHERE price >= $1 AND price <= $2`,
        from, to,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status,
            &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *productRepository) ListByPriceSort(ctx context.Context, order string) ([]contract.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''),
            COALESCE(category, ''), price, quantity
         FROM product ORDER BY price `+order,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status,
            &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *productRepository) ListByCreatedAtSort(ctx context.Context, order string) ([]contract.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''),
            COALESCE(category, ''), price, quantity
         FROM product ORDER BY created_at `+order,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status,
            &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *productRepository) SearchInDescription(ctx context.Context, query string) ([]contract.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''),
            COALESCE(category, ''), price, quantity
         FROM product WHERE description ILIKE '%' || $1 || '%'`,
        query,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status,
            &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *productRepository) SearchByName(ctx context.Context, query string) ([]contract.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''),
            COALESCE(category, ''), price, quantity
         FROM product WHERE name ILIKE '%' || $1 || '%'`,
        query,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status,
            &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *productRepository) UpdateName(
    ctx context.Context,
    productID, newName string,
    version int,
    newStatus contract.ProductStatus,
    newCategory *string,
    newPrice *uint64,
    newDescription *string,
    rejectionReason *contract.ProductRejectionReason,
) error {
    result, err := r.pool.Exec(ctx,
        `UPDATE product SET name = $1, status = $2,
            approve_reason = CASE WHEN $2 = $3 THEN NULL ELSE approve_reason END,
            rejection_reason = CASE
                WHEN $4::text IS NOT NULL THEN $4::text
                WHEN $2 = $3 THEN NULL
                ELSE rejection_reason END,
            category = COALESCE($5, category),
            price = COALESCE($6, price),
            description = COALESCE($7, description),
            version = version + 1, updated_at = NOW()
         WHERE id = $8 AND version = $9`,
        newName, newStatus, contract.ProductStatusPending, rejectionReason,
        newCategory, newPrice, newDescription, productID, version,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *productRepository) UpdatePrice(
    ctx context.Context,
    productID string,
    price uint64,
    version int,
    resetModeration bool,
) error {
    query := `UPDATE product SET price = $1, version = version + 1, updated_at = NOW()
              WHERE id = $2 AND version = $3`
    if resetModeration {
        query = `UPDATE product SET price = $1, status = 'pending',
            approve_reason = NULL, rejection_reason = NULL,
            version = version + 1, updated_at = NOW()
            WHERE id = $2 AND version = $3`
    }

    result, err := r.pool.Exec(ctx, query, price, productID, version)
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *productRepository) UpdateQuantity(ctx context.Context, productID string, quantity uint64, version int) error {
    result, err := r.pool.Exec(ctx,
        `UPDATE product SET quantity = $1, version = version + 1, updated_at = NOW()
         WHERE id = $2 AND version = $3`,
        quantity, productID, version,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *productRepository) Reject(
    ctx context.Context,
    productID string,
    version int,
    rejectionReason contract.ProductRejectionReason,
) error {
    result, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, rejection_reason = $2, version = version + 1, updated_at = NOW()
         WHERE id = $3 AND version = $4`,
        contract.ProductStatusRejected, rejectionReason, productID, version,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *productRepository) Restore(ctx context.Context, productID string, version int) error {
    result, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, deleted_at = NULL, version = version + 1, updated_at = NOW()
         WHERE id = $2 AND version = $3`,
        contract.ProductStatusPending, productID, version,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *productRepository) Delete(ctx context.Context, productID string, version int) error {
    result, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, deleted_at = NOW(), version = version + 1, updated_at = NOW()
         WHERE id = $2 AND version = $3`,
        contract.ProductStatusDeleted, productID, version,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *productRepository) Unblock(ctx context.Context, productID string, version int) error {
    result, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, blocked_at = NULL, version = version + 1, updated_at = NOW()
         WHERE id = $2 AND version = $3`,
        contract.ProductStatusApproved, productID, version,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *productRepository) Block(ctx context.Context, productID string, version int) error {
    result, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, blocked_at = NOW(), version = version + 1, updated_at = NOW()
         WHERE id = $2 AND version = $3`,
        contract.ProductStatusBlocked, productID, version,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *productRepository) Approve(
    ctx context.Context,
    productID string,
    version int,
    approveReason contract.ProductApproveReason,
) error {
    result, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, approve_reason = $2, version = version + 1, updated_at = NOW()
         WHERE id = $3 AND version = $4`,
        contract.ProductStatusApproved, approveReason, productID, version,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}
