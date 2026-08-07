package products

import (
	"context"
	"errors"

	"architecture-bricks/contract"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ productRepositoryContract = (*ProductRepository)(nil)

type productRepositoryContract interface {
	Create(ctx context.Context, params contract.CreateProduct) error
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
