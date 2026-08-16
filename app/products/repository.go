package products

import (
	"context"
	"errors"

	"architecture-bricks/app/products/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.ProductRepository = (*ProductRepository)(nil)

// ProductRepository — реализация репозитория товара поверх PostgreSQL.
type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, product *domain.Product) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO product (id, name, user_id, status, version)
		VALUES ($1, $2, $3, $4, $5)`,
		product.ID(), product.Name(), product.UserID(), product.Status(), product.Version(),
	)
	if err != nil {
		return r.mapError(err)
	}

	return nil
}

func (r *ProductRepository) mapError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrProductAlreadyExists
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrProductNotFound
	}

	return err
}

func (r *ProductRepository) Get(ctx context.Context, id string) (*domain.Product, error) {
	var (
		productID      string
		userID         string
		name           string
		status         string
		approveReason  string
		rejectionReason string
		version        int
	)

	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, name, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version
		FROM product
		WHERE id = $1`, id,
	).Scan(&productID, &userID, &name, &status, &approveReason, &rejectionReason, &version)
	if err != nil {
		return nil, r.mapError(err)
	}

	return domain.NewExistingProduct(productID, userID, name, status, approveReason, rejectionReason, version)
}

func (r *ProductRepository) Update(ctx context.Context, product *domain.Product) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE product
		SET name = $1, status = $2, approve_reason = $3, rejection_reason = $4, version = version + 1
		WHERE id = $5 AND version = $6`,
		product.Name(), product.Status(), product.ApproveReason(), product.RejectionReason(), product.ID(), product.Version()-1,
	)
	if err != nil {
		return r.mapError(err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return nil
}
