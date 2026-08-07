package products

import (
    "context"
    "errors"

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

// UpdateName обновляет название товара с использованием оптимистичной блокировки.
func (r *ProductRepository) UpdateName(ctx context.Context, productID string, name string, version int) error {
    commandTag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET name = $1, version = version + 1
        WHERE id = $2 AND version = $3
    `, name, productID, version)

    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return errProductAlreadyChanged
    }

    return nil
}
