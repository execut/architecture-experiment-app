package products

import (
    "context"
    "errors"

    "architecture-bricks/contract"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

// ProductRepository — порт репозитория товара. Реализация скрывает детали
// работы с хранилищем от прикладного сервиса.
type ProductRepository interface {
    Create(ctx context.Context, product contract.Product) error
    Get(ctx context.Context, productID string) (contract.Product, error)
    GetWithVersion(ctx context.Context, productID string) (contract.Product, int, error)
    UpdateName(ctx context.Context, productID string, version int, name string) error
    Approve(ctx context.Context, productID string, version int) error
    Reject(ctx context.Context, productID string, version int) error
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
    _, err := r.pool.Exec(ctx, `
        INSERT INTO product (id, name, user_id, status)
        VALUES ($1, $2, $3, $4)`,
        product.ID, product.Name, product.UserID, product.Status)

    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    return nil
}

// Get возвращает параметры товара по идентификатору. Если запись не найдена,
// возвращается бизнес-ошибка ErrProductNotFound.
func (r *postgresProductRepository) Get(ctx context.Context, productID string) (contract.Product, error) {
    var product contract.Product

    err := r.pool.QueryRow(ctx, `
        SELECT id, name, user_id, status,
               COALESCE(approve_reason, ''), COALESCE(rejection_reason, '')
        FROM product
        WHERE id = $1`, productID).Scan(
        &product.ID, &product.Name, &product.UserID, &product.Status,
        &product.ApproveReason, &product.RejectionReason)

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
        SELECT id, name, user_id, status,
               COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version
        FROM product
        WHERE id = $1`, productID).Scan(
        &product.ID, &product.Name, &product.UserID, &product.Status,
        &product.ApproveReason, &product.RejectionReason, &version)

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, 0, contract.ErrProductNotFound
        }

        return contract.Product{}, 0, err
    }

    return product, version, nil
}

// UpdateName обновляет название товара с проверкой версии (оптимистичная
// блокировка). Если ни одна запись не обновлена (версия изменилась),
// возвращается ErrProductAlreadyChanged.
func (r *postgresProductRepository) UpdateName(ctx context.Context, productID string, version int, name string) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET name = $1, version = version + 1, updated_at = NOW()
        WHERE id = $2 AND version = $3`, name, productID, version)

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

// Reject переводит товар в статус rejected с причиной отклонения Moderator.
// Обновление выполняется с проверкой версии (оптимистичная блокировка).
func (r *postgresProductRepository) Reject(ctx context.Context, productID string, version int) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, rejection_reason = $2, version = version + 1, updated_at = NOW()
        WHERE id = $3 AND version = $4`,
        contract.ProductStatusRejected, contract.ProductRejectionReasonModerator, productID, version)

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

// Approve переводит товар в статус approved с причиной одобрения Moderator.
// Обновление выполняется с проверкой версии (оптимистичная блокировка).
func (r *postgresProductRepository) Approve(ctx context.Context, productID string, version int) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET status = $1, approve_reason = $2, version = version + 1, updated_at = NOW()
        WHERE id = $3 AND version = $4`,
        contract.ProductStatusApproved, contract.ProductApproveReasonModerator, productID, version)

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}
