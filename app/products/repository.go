package products

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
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

func (r *ProductRepository) FindByID(ctx context.Context, id string) (*domain.Product, error) {
	var (
		name          string
		userID        string
		status        string
		approveReason *string
		version       int
	)

	err := r.pool.QueryRow(ctx,
		`SELECT name, user_id, status, approve_reason, version FROM product WHERE id = $1`,
		id,
	).Scan(&name, &userID, &status, &approveReason, &version)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrProductNotFound
		}

		return nil, err
	}

	reason := ""
	if approveReason != nil {
		reason = *approveReason
	}

	return domain.RestoreProduct(id, userID, name, status, reason, version)
}

func (r *ProductRepository) Update(ctx context.Context, product *domain.Product) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE product SET name = $1, status = $2, approve_reason = $3, version = version + 1 WHERE id = $4 AND version = $5`,
		product.Name(), product.Status(), product.ApproveReason(), product.ID(), product.Version()-1,
	)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return nil
}
