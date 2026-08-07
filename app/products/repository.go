package products

import (
    "context"
    "errors"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var (
    errProductAlreadyExists = errors.New("product already exists")
    errProductNotFound      = errors.New("product not found")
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
    _, err := r.pool.Exec(ctx, `
        INSERT INTO product (id, name, user_id, status, version)
        VALUES ($1, $2, $3, $4, $5)
    `, product.ID, product.Name, product.UserID, product.Status, product.Version)

    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return errProductAlreadyExists
        }

        return err
    }

    return nil
}

// Get возвращает товар по его идентификатору.
func (r *ProductRepository) Get(ctx context.Context, productID string) (Product, error) {
    var product Product

    err := r.pool.QueryRow(ctx, `
        SELECT id, name, user_id, status, version
        FROM product
        WHERE id = $1
    `, productID).Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &product.Version)

    if errors.Is(err, pgx.ErrNoRows) {
        return Product{}, errProductNotFound
    }

    if err != nil {
        return Product{}, err
    }

    return product, nil
}
