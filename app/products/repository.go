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
        SELECT id, name, user_id, status
        FROM product
        WHERE id = $1`, productID).Scan(
        &product.ID, &product.Name, &product.UserID, &product.Status)

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, contract.ErrProductNotFound
        }

        return contract.Product{}, err
    }

    return product, nil
}
