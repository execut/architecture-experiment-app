package products

import (
    "context"
    "errors"
    "strconv"

    "architecture-bricks/contract"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/google/uuid"
)

type ProductRepository struct {
    pool *pgxpool.Pool
}

type CreateParams struct {
    ProductID      string
    UserID         string
    Name           string
    Category       string
    Price          uint64
    Quantity       uint64
    Description    string
    IdempotencyKey string
}

func NewProductRepository(ctx context.Context, databaseURL string) (*ProductRepository, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &ProductRepository{pool: pool}, nil
}

func (r *ProductRepository) Create(ctx context.Context, params CreateParams) error {
    var idempotencyKey interface{}
    if params.IdempotencyKey != "" {
        idempotencyKey = params.IdempotencyKey
    }

    tag, err := r.pool.Exec(ctx,
        `INSERT INTO product (id, name, user_id, category, price, quantity, description, idempotency_key)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (id) DO NOTHING`,
        params.ProductID,
        params.Name,
        params.UserID,
        params.Category,
        params.Price,
        params.Quantity,
        params.Description,
        idempotencyKey,
    )
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        if params.IdempotencyKey != "" {
            var existingKey *string

            if err := r.pool.QueryRow(ctx,
                `SELECT idempotency_key FROM product WHERE id = $1`,
                params.ProductID,
            ).Scan(&existingKey); err == nil && existingKey != nil && *existingKey == params.IdempotencyKey {
                return nil
            }
        }

        return contract.ErrProductAlreadyExists
    }

    return nil
}

func isUniqueViolation(err error) bool {
    var pgErr *pgconn.PgError
    return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (r *ProductRepository) Get(ctx context.Context, productID string, includeTimestamps bool) (contract.Product, int, error) {
    var product contract.Product
    var version int
    var approveReason *string
    var rejectionReason *string

    query := `SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description`
    if includeTimestamps {
        query += `, created_at::text, COALESCE(updated_at, created_at)::text`
    }
    query += `, version FROM product WHERE id = $1`

    var err error
    if includeTimestamps {
        err = r.pool.QueryRow(ctx, query, productID).Scan(
            &product.ID, &product.Name, &product.UserID, &product.Status, &approveReason, &rejectionReason,
            &product.Category, &product.Price, &product.Quantity, &product.Description, &product.CreatedAt, &product.UpdatedAt, &version,
        )
    } else {
        err = r.pool.QueryRow(ctx, query, productID).Scan(
            &product.ID, &product.Name, &product.UserID, &product.Status, &approveReason, &rejectionReason,
            &product.Category, &product.Price, &product.Quantity, &product.Description, &version,
        )
    }

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, 0, contract.ErrProductNotFound
        }

        return contract.Product{}, 0, err
    }

    if approveReason != nil {
        product.ApproveReason = contract.ProductApproveReason(*approveReason)
    }

    if rejectionReason != nil {
        product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
    }

    return product, version, nil
}

type UpdateParams struct {
    ProductID      string
    Version        int
    Name           string
    NewCategory    *string
    NewPrice       *uint64
    NewQuantity    *uint64
    NewDescription *string
}

func (r *ProductRepository) Update(ctx context.Context, params UpdateParams) error {
    query := `UPDATE product SET name = $1, status = $2, approve_reason = $3, rejection_reason = $4`
    args := []interface{}{params.Name, contract.ProductStatusPending, nil, nil}
    placeholders := 4

    if params.NewCategory != nil {
        placeholders++
        args = append(args, *params.NewCategory)
        query += `, category = $` + strconv.Itoa(placeholders)
    }

    if params.NewPrice != nil {
        placeholders++
        args = append(args, *params.NewPrice)
        query += `, price = $` + strconv.Itoa(placeholders)
    }

    if params.NewQuantity != nil {
        placeholders++
        args = append(args, *params.NewQuantity)
        query += `, quantity = $` + strconv.Itoa(placeholders)
    }

    if params.NewDescription != nil {
        placeholders++
        args = append(args, *params.NewDescription)
        query += `, description = $` + strconv.Itoa(placeholders)
    }

    placeholders++
    args = append(args, params.ProductID)
    query += `, version = version + 1 WHERE id = $` + strconv.Itoa(placeholders)

    placeholders++
    args = append(args, params.Version)
    query += ` AND version = $` + strconv.Itoa(placeholders)

    tag, err := r.pool.Exec(ctx, query, args...)
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *ProductRepository) Reject(
    ctx context.Context,
    productID string,
    version int,
    status contract.ProductStatus,
    reason contract.ProductRejectionReason,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, rejection_reason = $2, version = version + 1 WHERE id = $3 AND version = $4`,
        status,
        reason,
        productID,
        version,
    )
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *ProductRepository) AddEvent(
    ctx context.Context,
    entryID string,
    eventType contract.ProductEvent,
    payload map[string]interface{},
) error {
    _, err := r.pool.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(),
        entryID,
        eventType,
        payload,
    )

    return err
}

func (r *ProductRepository) History(ctx context.Context, productID string, eventType contract.ProductEvent, dateFrom string, dateTo string) ([]contract.ProductHistoryRow, error) {
    query := `SELECT id, event, payload->>'name', payload->>'moderator_id', payload->>'approve_reason', payload->>'rejection_reason', payload->>'quantity', payload->>'price', payload->>'reason'
         FROM event WHERE entry_id = $1`

    args := []interface{}{productID}

    if eventType != "" {
        args = append(args, eventType)
        query += ` AND event = $` + strconv.Itoa(len(args))
    }

    if dateFrom != "" {
        args = append(args, dateFrom)
        query += ` AND created_at >= $` + strconv.Itoa(len(args)) + `::timestamptz`
    }

    if dateTo != "" {
        args = append(args, dateTo)
        query += ` AND created_at <= $` + strconv.Itoa(len(args)) + `::timestamptz`
    }

    query += ` ORDER BY created_at ASC`

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var history []contract.ProductHistoryRow

    for rows.Next() {
        var row contract.ProductHistoryRow
        var name *string
        var moderatorID *string
        var approveReason *string
        var rejectionReason *string
        var quantity *string
        var price *string
        var reason *string

        if err := rows.Scan(&row.ID, &row.Event, &name, &moderatorID, &approveReason, &rejectionReason, &quantity, &price, &reason); err != nil {
            return nil, err
        }

        if name != nil {
            row.Name = *name
        }

        if moderatorID != nil {
            row.ModeratorID = *moderatorID
        }

        if approveReason != nil {
            row.ApproveReason = contract.ProductApproveReason(*approveReason)
        }

        if rejectionReason != nil {
            row.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
        }

        if quantity != nil {
            parsed, err := strconv.ParseUint(*quantity, 10, 64)
            if err != nil {
                return nil, err
            }
            row.Quantity = parsed
        }

        if price != nil {
            parsed, err := strconv.ParseUint(*price, 10, 64)
            if err != nil {
                return nil, err
            }
            row.Price = parsed
        }

        if reason != nil {
            row.Reason = *reason
        }

        if row.Event == contract.EventProductQuantityChanged || row.Event == contract.EventProductPriceChanged {
            row.ID = ""
        }

        history = append(history, row)
    }

    return history, rows.Err()
}

func (r *ProductRepository) HasRejectedEvent(ctx context.Context, productID string) (bool, error) {
    var exists bool

    err := r.pool.QueryRow(ctx,
        `SELECT EXISTS(SELECT 1 FROM event WHERE entry_id = $1 AND event = $2)`,
        productID,
        contract.EventProductRejected,
    ).Scan(&exists)

    return exists, err
}

func (r *ProductRepository) UpdatePrice(ctx context.Context, productID string, price uint64, version int, resetModeration bool) error {
    query := `UPDATE product SET price = $1`
    args := []interface{}{price}

    if resetModeration {
        args = append(args, contract.ProductStatusPending)
        query += `, status = $` + strconv.Itoa(len(args))

        args = append(args, nil)
        query += `, approve_reason = $` + strconv.Itoa(len(args))

        args = append(args, nil)
        query += `, rejection_reason = $` + strconv.Itoa(len(args))
    }

    args = append(args, productID)
    query += `, version = version + 1 WHERE id = $` + strconv.Itoa(len(args))

    args = append(args, version)
    query += ` AND version = $` + strconv.Itoa(len(args))

    tag, err := r.pool.Exec(ctx, query, args...)
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *ProductRepository) UpdateQuantity(ctx context.Context, productID string, quantity uint64, version int) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET quantity = $1, version = version + 1 WHERE id = $2 AND version = $3`,
        quantity,
        productID,
        version,
    )
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *ProductRepository) Block(ctx context.Context, productID string, version int) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, blocked_at = NOW(), version = version + 1 WHERE id = $2 AND version = $3`,
        contract.ProductStatusBlocked,
        productID,
        version,
    )
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *ProductRepository) Unblock(ctx context.Context, productID string, version int) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, blocked_at = NULL, version = version + 1 WHERE id = $2 AND version = $3`,
        contract.ProductStatusPending,
        productID,
        version,
    )
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *ProductRepository) Delete(ctx context.Context, productID string, version int) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, deleted_at = NOW(), version = version + 1 WHERE id = $2 AND version = $3`,
        contract.ProductStatusDeleted,
        productID,
        version,
    )
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *ProductRepository) Restore(ctx context.Context, productID string, version int) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, deleted_at = NULL, version = version + 1 WHERE id = $2 AND version = $3`,
        contract.ProductStatusPending,
        productID,
        version,
    )
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *ProductRepository) Rejected(ctx context.Context) ([]contract.Product, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT id, name, user_id, status, rejection_reason FROM product WHERE status = $1 ORDER BY created_at ASC`,
        contract.ProductStatusRejected,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product
        var rejectionReason *string

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &rejectionReason); err != nil {
            return nil, err
        }

        if rejectionReason != nil {
            product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *ProductRepository) Search(ctx context.Context, query string, searchIn string) ([]contract.Product, error) {
    like := "%" + query + "%"

    var sqlQuery string
    switch searchIn {
    case "description":
        sqlQuery = `SELECT id, name, user_id, status FROM product WHERE description ILIKE $1 ORDER BY created_at ASC`
    case "all":
        sqlQuery = `SELECT id, name, user_id, status FROM product WHERE name ILIKE $1 OR description ILIKE $1 ORDER BY created_at ASC`
    default:
        sqlQuery = `SELECT id, name, user_id, status FROM product WHERE name ILIKE $1 ORDER BY created_at ASC`
    }

    rows, err := r.pool.Query(ctx, sqlQuery, like)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *ProductRepository) List(
    ctx context.Context,
    status contract.ProductStatus,
    category string,
    priceFrom uint64,
    priceTo uint64,
    sortBy string,
    sortOrder string,
    createdFrom string,
    createdTo string,
) ([]contract.Product, error) {
    query := `SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price FROM product WHERE 1 = 1`
    var args []interface{}

    if status != "" {
        args = append(args, status)
        query += ` AND status = $` + strconv.Itoa(len(args))
    }

    if category != "" {
        args = append(args, category)
        query += ` AND category = $` + strconv.Itoa(len(args))
    }

    if priceFrom > 0 {
        args = append(args, priceFrom)
        query += ` AND price >= $` + strconv.Itoa(len(args))
    }

    if priceTo > 0 {
        args = append(args, priceTo)
        query += ` AND price <= $` + strconv.Itoa(len(args))
    }

    if createdFrom != "" {
        args = append(args, createdFrom)
        query += ` AND created_at >= $` + strconv.Itoa(len(args)) + `::timestamptz`
    }

    if createdTo != "" {
        args = append(args, createdTo)
        query += ` AND created_at <= $` + strconv.Itoa(len(args)) + `::timestamptz`
    }

    switch sortBy {
    case "price":
        direction := "ASC"
        if sortOrder == "desc" {
            direction = "DESC"
        }
        query += ` ORDER BY price ` + direction
    case "created_at":
        direction := "ASC"
        if sortOrder == "desc" {
            direction = "DESC"
        }
        query += ` ORDER BY created_at ` + direction
    default:
        query += ` ORDER BY created_at ASC`
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product
        var approveReason *string
        var rejectionReason *string

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &approveReason, &rejectionReason, &product.Category, &product.Price); err != nil {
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

    return products, rows.Err()
}

func (r *ProductRepository) ModerationStatistics(ctx context.Context, dateFrom string, dateTo string) (contract.ModerationStats, error) {
    var stats contract.ModerationStats

    err := r.pool.QueryRow(ctx,
        `SELECT
             COUNT(*) FILTER (WHERE event = $1),
             COUNT(*) FILTER (WHERE event = $2),
             COUNT(*) FILTER (WHERE event = $3)
         FROM event
         WHERE created_at >= $4::timestamptz AND created_at <= $5::timestamptz`,
        contract.EventProductCreated,
        contract.EventProductApproved,
        contract.EventProductRejected,
        dateFrom,
        dateTo,
    ).Scan(&stats.TotalCreated, &stats.TotalApproved, &stats.TotalRejected)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    stats.PeriodStart = dateFrom
    stats.PeriodEnd = dateTo

    rows, err := r.pool.Query(ctx,
        `SELECT
             payload->>'moderator_id',
             COUNT(*) FILTER (WHERE event = $1),
             COUNT(*) FILTER (WHERE event = $2)
         FROM event
         WHERE created_at >= $3::timestamptz AND created_at <= $4::timestamptz
           AND event IN ($1, $2)
           AND payload->>'moderator_id' IS NOT NULL
         GROUP BY payload->>'moderator_id'`,
        contract.EventProductApproved,
        contract.EventProductRejected,
        dateFrom,
        dateTo,
    )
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

    return stats, rows.Err()
}

func (r *ProductRepository) Pending(ctx context.Context, page uint64, limit uint64) ([]contract.Product, error) {
    query := `SELECT id, name, user_id, status FROM product WHERE status = $1 ORDER BY created_at ASC`

    var args []interface{}
    args = append(args, contract.ProductStatusPending)

    if limit > 0 {
        args = append(args, limit)
        query += ` LIMIT $` + strconv.Itoa(len(args))

        offset := (page - 1) * limit
        args = append(args, offset)
        query += ` OFFSET $` + strconv.Itoa(len(args))
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product

    for rows.Next() {
        var product contract.Product

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (r *ProductRepository) Approve(
    ctx context.Context,
    productID string,
    version int,
    status contract.ProductStatus,
    reason contract.ProductApproveReason,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, approve_reason = $2, version = version + 1 WHERE id = $3 AND version = $4`,
        status,
        reason,
        productID,
        version,
    )
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}
