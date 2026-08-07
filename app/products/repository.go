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
	Approve(ctx context.Context, productID string, version int) error
	Reject(ctx context.Context, productID string, version int) error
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
	var approveReason *string
	var rejectionReason *string

	err := r.pool.QueryRow(ctx, `SELECT id, name, user_id, status, approve_reason, rejection_reason, version FROM product WHERE id = $1`, productID).
		Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &approveReason, &rejectionReason, &version)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return contract.Product{}, 0, contract.ErrProductNotFound
		}

		return contract.Product{}, 0, err
	}

	if approveReason != nil {
		product.ApproveReason = contract.ProductApproveReason(*approveReason)
	}

	if rejectionReason != nil {
		product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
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

func (r *ProductRepository) Approve(ctx context.Context, productID string, version int) error {
	tag, err := r.pool.Exec(ctx, `UPDATE product SET status = $1, approve_reason = $2, version = version + 1 WHERE id = $3 AND version = $4`,
		contract.ProductStatusApproved, contract.ProductApproveReasonModerator, productID, version)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	return nil
}

func (r *ProductRepository) Reject(ctx context.Context, productID string, version int) error {
	tag, err := r.pool.Exec(ctx, `UPDATE product SET status = $1, rejection_reason = $2, version = version + 1 WHERE id = $3 AND version = $4`,
		contract.ProductStatusRejected, contract.ProductRejectionReasonModerator, productID, version)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	return nil
}
