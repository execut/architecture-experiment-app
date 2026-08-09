package products

import (
    "context"
    "errors"

    "architecture-bricks/contract"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ ProductRepository = (*productRepository)(nil)

type productRepository struct {
    pool *pgxpool.Pool
}

func newProductRepository(ctx context.Context, databaseURL string) (*productRepository, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &productRepository{pool: pool}, nil
}

func (r *productRepository) Create(ctx context.Context, productID, userID, name string, version int) error {
    _, err := r.pool.Exec(ctx,
        `INSERT INTO product (id, user_id, name, status, version) VALUES ($1, $2, $3, $4, $5)`,
        productID, userID, name, contract.ProductStatusPending, version,
    )
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    return nil
}

func (r *productRepository) Get(ctx context.Context, productID string) (contract.Product, int, error) {
    var product contract.Product
    var version int

    err := r.pool.QueryRow(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version
         FROM product WHERE id = $1`,
        productID,
    ).Scan(&product.ID, &product.Name, &product.UserID, &product.Status,
        &product.ApproveReason, &product.RejectionReason, &version)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, 0, contract.ErrProductNotFound
        }

        return contract.Product{}, 0, err
    }

    return product, version, nil
}

func (r *productRepository) UpdateName(ctx context.Context, productID, newName string, version int) error {
    result, err := r.pool.Exec(ctx,
        `UPDATE product SET name = $1, version = version + 1, updated_at = NOW()
         WHERE id = $2 AND version = $3`,
        newName, productID, version,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *productRepository) Reject(ctx context.Context, productID string, version int) error {
    result, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, rejection_reason = $2, version = version + 1, updated_at = NOW()
         WHERE id = $3 AND version = $4`,
        contract.ProductStatusRejected, contract.ProductRejectionReasonModerator, productID, version,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (r *productRepository) Approve(ctx context.Context, productID string, version int) error {
    result, err := r.pool.Exec(ctx,
        `UPDATE product SET status = $1, approve_reason = $2, version = version + 1, updated_at = NOW()
         WHERE id = $3 AND version = $4`,
        contract.ProductStatusApproved, contract.ProductApproveReasonModerator, productID, version,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}
