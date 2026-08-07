package products

import (
	"context"
	"errors"

	"architecture-bricks/contract"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ productRepositoryContract = (*ProductRepository)(nil)

type productRepositoryContract interface {
	Create(ctx context.Context, params contract.CreateProduct) error
	Get(ctx context.Context, productID string) (contract.Product, int, error)
	UpdateName(ctx context.Context, productID string, name string, version int) error
}

type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, params contract.CreateProduct) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO product (id, name, user_id, status, version) VALUES ($1, $2, $3, $4, $5)`,
		params.ProductID, params.Name, params.UserID, contract.ProductStatusPending, 1)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return contract.ErrProductAlreadyExists
		}

		return err
	}

	return nil
}

func (r *ProductRepository) Get(ctx context.Context, productID string) (contract.Product, int, error) {
	var product contract.Product
	var version int

	err := r.pool.QueryRow(ctx, `SELECT id, name, user_id, status, version FROM product WHERE id = $1`, productID).
		Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &version)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return contract.Product{}, 0, contract.ErrProductNotFound
		}

		return contract.Product{}, 0, err
	}

	return product, version, nil
}

func (r *ProductRepository) UpdateName(ctx context.Context, productID string, name string, version int) error {
	tag, err := r.pool.Exec(ctx, `UPDATE product SET name = $1, version = version + 1 WHERE id = $2 AND version = $3`,
		name, productID, version)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	return nil
}
