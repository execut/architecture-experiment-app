package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

// ProductRepository — порт репозитория товара. Реализация скрывает детали
// работы с хранилищем от прикладного сервиса.
type ProductRepository interface {
    Create(ctx context.Context, product contract.Product) error
    FindByIdempotencyKey(ctx context.Context, idempotencyKey string) (contract.Product, error)
    Get(ctx context.Context, productID string, includeTimestamps bool) (contract.Product, error)
    GetWithVersion(ctx context.Context, productID string) (contract.Product, int, error)
    Update(ctx context.Context, productID string, version int, update contract.ProductUpdate) error
    UpdatePrice(ctx context.Context, productID string, version int, price uint64, newStatus contract.ProductStatus) error
    UpdateQuantity(ctx context.Context, productID string, version int, quantity uint64) error
    Approve(ctx context.Context, productID string, version int, reason contract.ProductApproveReason) error
    Reject(ctx context.Context, productID string, version int, reason contract.ProductRejectionReason) error
    WasPreviouslyRejected(ctx context.Context, productID string) (bool, error)
    AddEvent(ctx context.Context, productID string, event contract.ProductEventRecord) error
    History(ctx context.Context, productID string, eventType contract.ProductEvent, dateFrom string, dateTo string) ([]contract.ProductHistoryRow, error)
    Pending(ctx context.Context, page uint64, limit uint64) ([]contract.Product, error)
    Rejected(ctx context.Context) ([]contract.Product, error)
    List(ctx context.Context, params contract.ListProducts) ([]contract.Product, error)
    Search(ctx context.Context, query string, searchIn string) ([]contract.Product, error)
    Stats(ctx context.Context, dateFrom string, dateTo string) (contract.ModerationStats, error)
    Delete(ctx context.Context, productID string, version int) error
    Restore(ctx context.Context, productID string, version int) error
    Block(ctx context.Context, productID string, version int) error
    Unblock(ctx context.Context, productID string, version int) error
}

var _ ProductRepository = (*postgresProductRepository)(nil)

// postgresProductRepository — реализация репозитория товара на основе PostgreSQL.
type postgresProductRepository struct {
    pool *pgxpool.Pool
}

func NewPostgresProductRepository(pool *pgxpool.Pool) *postgresProductRepository {
    return &postgresProductRepository{pool: pool}
}

// Create сохраняет новый товар в БД. За счёт уникального первичного ключа
// повторная вставка приводит к ошибке уникальности, которая маппится
// в бизнес-ошибку ErrProductAlreadyExists.
func (r *postgresProductRepository) Create(ctx context.Context, product contract.Product) error {
    var idempotencyKey interface{}
    if product.IdempotencyKey != "" {
        idempotencyKey = product.IdempotencyKey
    }

    _, err := r.pool.Exec(ctx, `
        INSERT INTO product (id, name, user_id, status, category, price, quantity, description, updated_at, idempotency_key)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), $9)`,
        product.ID, product.Name, product.UserID, product.Status, product.Category, product.Price, product.Quantity, product.Description, idempotencyKey)

    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    return nil
}

// FindByIdempotencyKey возвращает товар по ключу идемпотентности. Если запись
// не найдена, возвращается ErrProductNotFound.
func (r *postgresProductRepository) FindByIdempotencyKey(ctx context.Context, idempotencyKey string) (contract.Product, error) {
    var product contract.Product

    err := r.pool.QueryRow(ctx, `
        SELECT id, name, user_id, status
        FROM product
        WHERE idempotency_key = $1`, idempotencyKey).Scan(
        &product.ID, &product.Name, &product.UserID, &product.Status)

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, contract.ErrProductNotFound
        }

        return contract.Product{}, err
    }

    return product, nil
}

// Get возвращает параметры товара по идентификатору. Если запись не найдена,
// возвращается бизнес-ошибка ErrProductNotFound.
func (r *postgresProductRepository) Get(ctx context.Context, productID string, includeTimestamps bool) (contract.Product, error) {
    var product contract.Product

    selectClause := `id, name, user_id, status, category, price, quantity, description,
               COALESCE(approve_reason, ''), COALESCE(rejection_reason, '')`
    scanArgs := []interface{}{
        &product.ID, &product.Name, &product.UserID, &product.Status,
        &product.Category, &product.Price, &product.Quantity, &product.Description,
        &product.ApproveReason, &product.RejectionReason,
    }

    if includeTimestamps {
        selectClause += `, created_at::text, COALESCE(updated_at::text, '')`
        scanArgs = append(scanArgs, &product.CreatedAt, &product.UpdatedAt)
    }

    query := fmt.Sprintf(`
        SELECT %s
        FROM product
        WHERE id = $1`, selectClause)

    err := r.pool.QueryRow(ctx, query, productID).Scan(scanArgs...)

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, contract.ErrProductNotFound
        }

        return contract.Product{}, err
    }

    return product, nil
}

// GetWithVersion возвращает параметры товара вместе с его версией
// для оптимистичной блокировки. Если запись не найдена, возвращается
// ErrProductNotFound.
func (r *postgresProductRepository) GetWithVersion(ctx context.Context, productID string) (contract.Product, int, error) {
    var product contract.Product
    var version int

    err := r.pool.QueryRow(ctx, `
        SELECT id, name, user_id, status, category, price, quantity, description,
               COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version
        FROM product
        WHERE id = $1`, productID).Scan(
        &product.ID, &product.Name, &product.UserID, &product.Status, &product.Category, &product.Price, &product.Quantity, &product.Description,
        &product.ApproveReason, &product.RejectionReason, &version)

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, 0, contract.ErrProductNotFound
        }

        return contract.Product{}, 0, err
    }

    return product, version, nil
}

// Update обновляет название и опциональные поля товара с проверкой версии
// (оптимистичная блокировка). Дополнительно меняет статус и очищает причины —
// чтобы после правки одобренного/отклонённого товара он снова прошёл модерацию.
func (r *postgresProductRepository) Update(ctx context.Context, productID string, version int, upd contract.ProductUpdate) error {
    query := `UPDATE product
        SET name = $1, status = $2, approve_reason = NULL,
            rejection_reason = CASE WHEN $2 = 'rejected' THEN 'Auto' ELSE NULL END,
            version = version + 1, updated_at = NOW()`
    args := []interface{}{upd.Name, upd.NewStatus}
    argIdx := 3

    if upd.Category != nil {
        args = append(args, *upd.Category)
        query += fmt.Sprintf(`, category = $%d`, argIdx)
        argIdx++
    }
    if upd.Price != nil {
        args = append(args, *upd.Price)
        query += fmt.Sprintf(`, price = $%d`, argIdx)
        argIdx++
    }
    if upd.Quantity != nil {
        args = append(args, *upd.Quantity)
        query += fmt.Sprintf(`, quantity = $%d`, argIdx)
        argIdx++
    }
    if upd.Description != nil {
        args = append(args, *upd.Description)
        query += fmt.Sprintf(`, description = $%d`, argIdx)
        argIdx++
    }

    args = append(args, productID, version)
    query += fmt.Sprintf(` WHERE id = $%d AND version = $%d`, argIdx, argIdx+1)

    tag, err := r.pool.Exec(ctx, query, args...)
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

// UpdatePrice обновляет цену товара и (опционально) статус с проверкой версии
// (оптимистичная блокировка).
func (r *postgresProductRepository) UpdatePrice(ctx context.Context, productID string, version int, price uint64, newStatus contract.ProductStatus) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET price = $1, status = $2,
            approve_reason = CASE WHEN $2 = $5 THEN NULL ELSE approve_reason END,
            rejection_reason = CASE WHEN $2 = $5 THEN NULL ELSE rejection_reason END,
            version = version + 1, updated_at = NOW()
        WHERE id = $3 AND version = $4`,
        price, newStatus, productID, version, contract.ProductStatusPending)

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

// UpdateQuantity обновляет количество товара на складе с проверкой версии
// (оптимистичная блокировка).
func (r *postgresProductRepository) UpdateQuantity(ctx context.Context, productID string, version int, quantity uint64) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET quantity = $1, version = version + 1, updated_at = NOW()
        WHERE id = $2 AND version = $3`, quantity, productID, version)

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

// Reject переводит товар в статус rejected с указанной причиной отклонения.
// Обновление выполняется с проверкой версии (оптимистичная блокировка).
func (r *postgresProductRepository) Reject(ctx context.Context, productID string, version int, reason contract.ProductRejectionReason) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, rejection_reason = $2, version = version + 1, updated_at = NOW()
        WHERE id = $3 AND version = $4`,
        contract.ProductStatusRejected, reason, productID, version)

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

// WasPreviouslyRejected возвращает true, если у товара уже есть событие
// отклонения в истории (т.е. это повторное отклонение).
func (r *postgresProductRepository) WasPreviouslyRejected(ctx context.Context, productID string) (bool, error) {
    var exists bool

    err := r.pool.QueryRow(ctx, `
        SELECT EXISTS(
            SELECT 1 FROM event
            WHERE entry_id = $1 AND event = $2
        )`,
        productID, string(contract.EventProductRejected)).Scan(&exists)
    if err != nil {
        return false, err
    }

    return exists, nil
}

// AddEvent записывает событие в историю товара.
func (r *postgresProductRepository) AddEvent(ctx context.Context, productID string, event contract.ProductEventRecord) error {
    payload, err := json.Marshal(event.Payload)
    if err != nil {
        return err
    }

    _, err = r.pool.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), productID, string(event.Type), payload)

    return err
}

// History возвращает события товара в хронологическом порядке.
func (r *postgresProductRepository) History(ctx context.Context, productID string, eventType contract.ProductEvent, dateFrom string, dateTo string) ([]contract.ProductHistoryRow, error) {
    query := `
        SELECT id, event, payload
        FROM event
        WHERE entry_id = $1`
    args := []interface{}{productID}

    if eventType != "" {
        args = append(args, string(eventType))
        query += fmt.Sprintf(` AND event = $%d`, len(args))
    }

    if dateFrom != "" {
        args = append(args, dateFrom)
        query += fmt.Sprintf(` AND created_at >= $%d::date`, len(args))
    }

    if dateTo != "" {
        args = append(args, dateTo)
        query += fmt.Sprintf(` AND created_at <= $%d::date`, len(args))
    }

    query += ` ORDER BY created_at`

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    result := make([]contract.ProductHistoryRow, 0)
    for rows.Next() {
        var id string
        var eventType string
        var payload []byte
        if err := rows.Scan(&id, &eventType, &payload); err != nil {
            return nil, err
        }

        var p contract.ProductEventPayload
        if err := json.Unmarshal(payload, &p); err != nil {
            return nil, err
        }

        eventAsType := contract.ProductEvent(eventType)
        rowID := id
        if eventAsType == contract.EventProductQuantityChanged || eventAsType == contract.EventProductPriceChanged {
            rowID = ""
        }

        result = append(result, contract.ProductHistoryRow{
            ID:              rowID,
            Event:           eventAsType,
            ModeratorID:     p.ModeratorID,
            Name:            p.Name,
            ApproveReason:   p.ApproveReason,
            RejectionReason: p.RejectionReason,
            Price:           p.Price,
            Quantity:        p.Quantity,
            Category:        p.Category,
            Reason:          p.Reason,
        })
    }

    return result, rows.Err()
}

// Rejected возвращает список отклонённых товаров (статус rejected).
func (r *postgresProductRepository) Rejected(ctx context.Context) ([]contract.Product, error) {
    rows, err := r.pool.Query(ctx, `
        SELECT id, name, user_id, status,
               COALESCE(approve_reason, ''), COALESCE(rejection_reason, '')
        FROM product
        WHERE status = $1
        ORDER BY created_at`, contract.ProductStatusRejected)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    result := make([]contract.Product, 0)
    for rows.Next() {
        var product contract.Product
        if err := rows.Scan(
            &product.ID, &product.Name, &product.UserID, &product.Status,
            &product.ApproveReason, &product.RejectionReason,
        ); err != nil {
            return nil, err
        }
        result = append(result, product)
    }

    return result, rows.Err()
}

// List возвращает товары с фильтрацией по статусу модерации.
func (r *postgresProductRepository) List(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    query := `
        SELECT id, name, user_id, status, category, price, quantity,
               COALESCE(approve_reason, ''), COALESCE(rejection_reason, '')
        FROM product
        WHERE 1 = 1`
    args := make([]interface{}, 0)

    if params.Status != "" {
        args = append(args, params.Status)
        query += fmt.Sprintf(` AND status = $%d`, len(args))
    }

    if params.Category != "" {
        args = append(args, params.Category)
        query += fmt.Sprintf(` AND category = $%d`, len(args))
    }

    if params.PriceFrom > 0 {
        args = append(args, params.PriceFrom)
        query += fmt.Sprintf(` AND price >= $%d`, len(args))
    }

    if params.PriceTo > 0 {
        args = append(args, params.PriceTo)
        query += fmt.Sprintf(` AND price <= $%d`, len(args))
    }

    if params.CreatedFrom != "" {
        args = append(args, params.CreatedFrom)
        query += fmt.Sprintf(` AND created_at >= $%d::date`, len(args))
    }

    if params.CreatedTo != "" {
        args = append(args, params.CreatedTo)
        query += fmt.Sprintf(` AND created_at <= $%d::date`, len(args))
    }

    switch params.SortBy {
    case "price":
        order := "ASC"
        if params.SortOrder == "desc" {
            order = "DESC"
        }
        query += ` ORDER BY price ` + order
    case "created_at":
        order := "ASC"
        if params.SortOrder == "desc" {
            order = "DESC"
        }
        query += ` ORDER BY created_at ` + order
    default:
        query += ` ORDER BY created_at`
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    result := make([]contract.Product, 0)
    for rows.Next() {
        var product contract.Product
        if err := rows.Scan(
            &product.ID, &product.Name, &product.UserID, &product.Status,
            &product.Category, &product.Price, &product.Quantity,
            &product.ApproveReason, &product.RejectionReason,
        ); err != nil {
            return nil, err
        }
        result = append(result, product)
    }

    return result, rows.Err()
}

// Search возвращает товары, у которых название или описание содержит искомую
// подстроку в зависимости от searchIn ("name", "description", "all").
func (r *postgresProductRepository) Search(ctx context.Context, query string, searchIn string) ([]contract.Product, error) {
    where := `name ILIKE '%' || $1 || '%'`
    switch searchIn {
    case "description":
        where = `description ILIKE '%' || $1 || '%'`
    case "all":
        where = `(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')`
    }

    rows, err := r.pool.Query(ctx, `
        SELECT id, name, user_id, status, category, price, quantity,
               COALESCE(approve_reason, ''), COALESCE(rejection_reason, '')
        FROM product
        WHERE `+where+`
        ORDER BY created_at`, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    result := make([]contract.Product, 0)
    for rows.Next() {
        var product contract.Product
        if err := rows.Scan(
            &product.ID, &product.Name, &product.UserID, &product.Status,
            &product.Category, &product.Price, &product.Quantity,
            &product.ApproveReason, &product.RejectionReason,
        ); err != nil {
            return nil, err
        }
        result = append(result, product)
    }

    return result, rows.Err()
}

// Stats возвращает статистику по модерации за указанный период.
func (r *postgresProductRepository) Stats(ctx context.Context, dateFrom string, dateTo string) (contract.ModerationStats, error) {
    var stats contract.ModerationStats

    err := r.pool.QueryRow(ctx, `
        SELECT
            COUNT(*) FILTER (WHERE event = $3) AS total_created,
            COUNT(*) FILTER (WHERE event = $4) AS total_approved,
            COUNT(*) FILTER (WHERE event = $5) AS total_rejected
        FROM event
        WHERE created_at >= $1::timestamptz AND created_at <= $2::timestamptz`,
        dateFrom, dateTo,
        string(contract.EventProductCreated),
        string(contract.EventProductApproved),
        string(contract.EventProductRejected),
    ).Scan(&stats.TotalCreated, &stats.TotalApproved, &stats.TotalRejected)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    stats.PeriodStart = dateFrom
    stats.PeriodEnd = dateTo

    rows, err := r.pool.Query(ctx, `
        SELECT COALESCE(payload->>'ModeratorID', '') AS moderator_id,
               COUNT(*) FILTER (WHERE event = $3) AS approved,
               COUNT(*) FILTER (WHERE event = $4) AS rejected
        FROM event
        WHERE created_at >= $1::timestamptz AND created_at <= $2::timestamptz
          AND event IN ($3, $4)
        GROUP BY payload->>'ModeratorID'`,
        dateFrom, dateTo,
        string(contract.EventProductApproved),
        string(contract.EventProductRejected),
    )
    if err != nil {
        return contract.ModerationStats{}, err
    }
    defer rows.Close()

    stats.ByModerator = make([]contract.ModeratorStat, 0)
    for rows.Next() {
        var m contract.ModeratorStat
        if err := rows.Scan(&m.ModeratorID, &m.TotalApproved, &m.TotalRejected); err != nil {
            return contract.ModerationStats{}, err
        }
        stats.ByModerator = append(stats.ByModerator, m)
    }

    return stats, rows.Err()
}

// Delete переводит товар в статус deleted (мягкое удаление). Обновление
// выполняется с проверкой версии (оптимистичная блокировка).
func (r *postgresProductRepository) Delete(ctx context.Context, productID string, version int) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, deleted_at = NOW(), version = version + 1, updated_at = NOW()
        WHERE id = $2 AND version = $3`,
        contract.ProductStatusDeleted, productID, version)

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

// Restore возвращает удалённый товар в статус pending (повторная модерация).
// Обновление выполняется с проверкой версии (оптимистичная блокировка).
func (r *postgresProductRepository) Restore(ctx context.Context, productID string, version int) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, deleted_at = NULL, approve_reason = NULL, rejection_reason = NULL,
            version = version + 1, updated_at = NOW()
        WHERE id = $2 AND version = $3`,
        contract.ProductStatusPending, productID, version)

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

// Block переводит товар в статус blocked (блокировка модератором).
// Обновление выполняется с проверкой версии (оптимистичная блокировка).
func (r *postgresProductRepository) Block(ctx context.Context, productID string, version int) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, blocked_at = NOW(), version = version + 1, updated_at = NOW()
        WHERE id = $2 AND version = $3`,
        contract.ProductStatusBlocked, productID, version)

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

// Unblock возвращает заблокированный товар в статус pending (повторная модерация).
// Обновление выполняется с проверкой версии (оптимистичная блокировка).
func (r *postgresProductRepository) Unblock(ctx context.Context, productID string, version int) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, blocked_at = NULL, version = version + 1, updated_at = NOW()
        WHERE id = $2 AND version = $3`,
        contract.ProductStatusPending, productID, version)

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *postgresProductRepository) Pending(ctx context.Context, page uint64, limit uint64) ([]contract.Product, error) {
    query := `
        SELECT id, name, user_id, status, category, price, quantity,
               COALESCE(approve_reason, ''), COALESCE(rejection_reason, '')
        FROM product
        WHERE status = $1
        ORDER BY created_at`
    args := []interface{}{contract.ProductStatusPending}

    if limit > 0 {
        if page < 1 {
            page = 1
        }
        offset := (page - 1) * limit
        query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
        args = append(args, limit, offset)
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    result := make([]contract.Product, 0)
    for rows.Next() {
        var product contract.Product
        if err := rows.Scan(
            &product.ID, &product.Name, &product.UserID, &product.Status,
            &product.Category, &product.Price, &product.Quantity,
            &product.ApproveReason, &product.RejectionReason,
        ); err != nil {
            return nil, err
        }
        result = append(result, product)
    }

    return result, rows.Err()
}

// Approve переводит товар в статус approved с указанной причиной одобрения.
// Обновление выполняется с проверкой версии (оптимистичная блокировка).
func (r *postgresProductRepository) Approve(ctx context.Context, productID string, version int, reason contract.ProductApproveReason) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, approve_reason = $2, version = version + 1, updated_at = NOW()
        WHERE id = $3 AND version = $4`,
        contract.ProductStatusApproved, reason, productID, version)

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}
