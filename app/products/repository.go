package products

import (
    "context"
    "errors"
    "strconv"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var (
    errProductAlreadyExists  = errors.New("product already exists")
    errProductNotFound       = errors.New("product not found")
    errProductAlreadyChanged = errors.New("product already changed by other request")
)

// ProductRepository — репозиторий товара, инкапсулирующий работу с хранилищем.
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

// Close закрывает пул соединений репозитория.
func (r *ProductRepository) Close(ctx context.Context) error {
    r.pool.Close()

    return nil
}

// Create сохраняет товар в хранилище.
func (r *ProductRepository) Create(ctx context.Context, product Product) error {
    var idempotencyKey interface{}
    if product.IdempotencyKey != "" {
        idempotencyKey = product.IdempotencyKey
    }

    _, err := r.pool.Exec(ctx, `
        INSERT INTO product (id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description, version, created_at, updated_at, idempotency_key)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW(), $12)
    `, product.ID, product.Name, product.UserID, product.Status, product.ApproveReason, product.RejectionReason, product.Category, product.Price, product.Quantity, product.Description, product.Version, idempotencyKey)

    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return errProductAlreadyExists
        }

        return err
    }

    return nil
}

// ExistsByIdempotencyKey возвращает true, если существует товар с данным ключом идемпотентности.
func (r *ProductRepository) ExistsByIdempotencyKey(ctx context.Context, key string) (bool, error) {
    var exists bool

    err := r.pool.QueryRow(ctx, `
        SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)
    `, key).Scan(&exists)

    if err != nil {
        return false, err
    }

    return exists, nil
}

// Get возвращает товар по его идентификатору.
func (r *ProductRepository) Get(ctx context.Context, productID string) (Product, error) {
    product, err := scanProduct(r.pool.QueryRow(ctx, `
        SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description, version, created_at, updated_at
        FROM product
        WHERE id = $1
    `, productID))

    if errors.Is(err, pgx.ErrNoRows) {
        return Product{}, errProductNotFound
    }

    if err != nil {
        return Product{}, err
    }

    return product, nil
}

// ListByStatus возвращает товары с указанным статусом.
func (r *ProductRepository) ListByStatus(ctx context.Context, status string) ([]Product, error) {
    rows, err := r.pool.Query(ctx, `
        SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description, version, created_at, updated_at
        FROM product
        WHERE status = $1
    `, status)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []Product

    for rows.Next() {
        product, err := scanProduct(rows)
        if err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

// Search возвращает товары по искомой строке в указанных полях.
func (r *ProductRepository) Search(ctx context.Context, query string, searchIn string) ([]Product, error) {
    condition := "name ILIKE '%' || $1 || '%'"
    switch searchIn {
    case "description":
        condition = "description ILIKE '%' || $1 || '%'"
    case "all":
        condition = "(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')"
    }

    sqlQuery := `SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description, version, created_at, updated_at FROM product WHERE ` + condition

    rows, err := r.pool.Query(ctx, sqlQuery, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []Product

    for rows.Next() {
        product, err := scanProduct(rows)
        if err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

// Delete помечает товар как удалённый с использованием оптимистичной блокировки.
func (r *ProductRepository) Delete(ctx context.Context, productID string, status string, version int) error {
    commandTag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, deleted_at = NOW(), version = version + 1
        WHERE id = $2 AND version = $3
    `, status, productID, version)

    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return errProductAlreadyChanged
    }

    return nil
}

// Restore восстанавливает удалённый товар с использованием оптимистичной блокировки.
func (r *ProductRepository) Restore(ctx context.Context, productID string, status string, version int) error {
    commandTag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, deleted_at = NULL, version = version + 1
        WHERE id = $2 AND version = $3
    `, status, productID, version)

    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return errProductAlreadyChanged
    }

    return nil
}

// UpdatePrice обновляет цену и статус товара с использованием оптимистичной блокировки.
func (r *ProductRepository) UpdatePrice(ctx context.Context, productID string, status string, approveReason string, rejectionReason string, price uint64, version int) error {
    commandTag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET price = $1, status = $2, approve_reason = $3, rejection_reason = $4, version = version + 1
        WHERE id = $5 AND version = $6
    `, price, status, approveReason, rejectionReason, productID, version)

    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return errProductAlreadyChanged
    }

    return nil
}

// UpdateQuantity обновляет количество товара с использованием оптимистичной блокировки.
func (r *ProductRepository) UpdateQuantity(ctx context.Context, productID string, quantity uint64, version int) error {
    commandTag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET quantity = $1, version = version + 1
        WHERE id = $2 AND version = $3
    `, quantity, productID, version)

    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return errProductAlreadyChanged
    }

    return nil
}

// Block блокирует товар с использованием оптимистичной блокировки.
func (r *ProductRepository) Block(ctx context.Context, productID string, status string, version int) error {
    commandTag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, blocked_at = NOW(), version = version + 1
        WHERE id = $2 AND version = $3
    `, status, productID, version)

    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return errProductAlreadyChanged
    }

    return nil
}

// Unblock разблокирует товар с использованием оптимистичной блокировки.
func (r *ProductRepository) Unblock(ctx context.Context, productID string, status string, version int) error {
    commandTag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, blocked_at = NULL, version = version + 1
        WHERE id = $2 AND version = $3
    `, status, productID, version)

    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return errProductAlreadyChanged
    }

    return nil
}

// ListByStatusPaginated возвращает товары со статусом с пагинацией.
func (r *ProductRepository) ListByStatusPaginated(ctx context.Context, status string, limit uint64, offset uint64) ([]Product, error) {
    rows, err := r.pool.Query(ctx, `
        SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description, version, created_at, updated_at
        FROM product
        WHERE status = $1
        ORDER BY created_at, id
        LIMIT $2 OFFSET $3
    `, status, limit, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []Product

    for rows.Next() {
        product, err := scanProduct(rows)
        if err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}
// ListFiltered возвращает товары по заданным фильтрам с сортировкой.
func (r *ProductRepository) ListFiltered(ctx context.Context, status string, category string, priceFrom uint64, priceTo uint64, createdFrom time.Time, createdTo time.Time, sortBy string, sortOrder string) ([]Product, error) {
    query := `SELECT id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description, version, created_at, updated_at FROM product WHERE 1 = 1`
    var conditions []string
    var args []interface{}

    if status != "" {
        conditions = append(conditions, "status = $"+strconv.Itoa(len(args)+1))
        args = append(args, status)
    }

    if category != "" {
        conditions = append(conditions, "category = $"+strconv.Itoa(len(args)+1))
        args = append(args, category)
    }

    if priceFrom > 0 {
        conditions = append(conditions, "price >= $"+strconv.Itoa(len(args)+1))
        args = append(args, priceFrom)
    }

    if priceTo > 0 {
        conditions = append(conditions, "price <= $"+strconv.Itoa(len(args)+1))
        args = append(args, priceTo)
    }

    if !createdFrom.IsZero() {
        conditions = append(conditions, "created_at >= $"+strconv.Itoa(len(args)+1))
        args = append(args, createdFrom)
    }

    if !createdTo.IsZero() {
        conditions = append(conditions, "created_at < $"+strconv.Itoa(len(args)+1))
        args = append(args, createdTo)
    }

    for _, condition := range conditions {
        query += " AND " + condition
    }

    if sortBy != "" {
        query += " ORDER BY " + sortBy + " " + sortOrder
    }

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []Product

    for rows.Next() {
        product, err := scanProduct(rows)
        if err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}
func scanProduct(row pgx.Row) (Product, error) {
    var product Product
    var approveReason *string
    var rejectionReason *string
    var updatedAt *time.Time

    err := row.Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &approveReason, &rejectionReason, &product.Category, &product.Price, &product.Quantity, &product.Description, &product.Version, &product.CreatedAt, &updatedAt)
    if err != nil {
        return Product{}, err
    }

    if approveReason != nil {
        product.ApproveReason = *approveReason
    }

    if rejectionReason != nil {
        product.RejectionReason = *rejectionReason
    }

    product.UpdatedAt = updatedAt

    return product, nil
}

// Update обновляет параметры товара с использованием оптимистичной блокировки.
func (r *ProductRepository) Update(ctx context.Context, productID string, name string, status string, approveReason string, rejectionReason string, category string, price uint64, quantity uint64, description string, version int) error {
    commandTag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET name = $1, status = $2, approve_reason = $3, rejection_reason = $4, category = $5, price = $6, quantity = $7, description = $8, version = version + 1
        WHERE id = $9 AND version = $10
    `, name, status, approveReason, rejectionReason, category, price, quantity, description, productID, version)

    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return errProductAlreadyChanged
    }

    return nil
}

// Reject обновляет статус и причину отклонения товара с использованием оптимистичной блокировки.
func (r *ProductRepository) Reject(ctx context.Context, productID string, status string, rejectionReason string, version int) error {
    commandTag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, rejection_reason = $2, version = version + 1
        WHERE id = $3 AND version = $4
    `, status, rejectionReason, productID, version)

    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return errProductAlreadyChanged
    }

    return nil
}
func (r *ProductRepository) Approve(ctx context.Context, productID string, status string, approveReason string, version int) error {
    commandTag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, approve_reason = $2, version = version + 1
        WHERE id = $3 AND version = $4
    `, status, approveReason, productID, version)

    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return errProductAlreadyChanged
    }

    return nil
}
