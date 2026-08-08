package products

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"architecture-bricks/app/products/domain"
)

// ProductRepository — реализация репозитория товаров.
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

func (r *ProductRepository) Create(ctx context.Context, product *domain.Product) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO product (id, name, user_id, status, version) VALUES ($1, $2, $3, $4, $5)`,
		product.ID(), product.Name(), product.UserID(), product.Status(), product.Version(),
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrProductAlreadyExists
		}

		return err
	}

	return nil
}
