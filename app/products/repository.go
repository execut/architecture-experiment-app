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

type ProductRepository struct {
    pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
    return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, product *domain.Product) error {
    _, err := r.pool.Exec(
        ctx,
        `INSERT INTO product (id, name, user_id, status, version) VALUES ($1, $2, $3, $4, $5)`,
        product.ID,
        product.Name,
        product.UserID,
        product.Status,
        product.Version,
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

func (r *ProductRepository) Get(ctx context.Context, id string) (*domain.Product, error) {
    var product domain.Product

    err := r.pool.QueryRow(
        ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE id = $1`,
        id,
    ).Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.Version)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, domain.ErrProductNotFound
        }

        return nil, err
    }

    return &product, nil
}

func (r *ProductRepository) Update(ctx context.Context, product *domain.Product, expectedVersion int) error {
    commandTag, err := r.pool.Exec(
        ctx,
        `UPDATE product SET name = $1, status = $2, approve_reason = $3, rejection_reason = $4, version = version + 1 WHERE id = $5 AND version = $6`,
        product.Name,
        product.Status,
        product.ApproveReason,
        product.RejectionReason,
        product.ID,
        expectedVersion,
    )
    if err != nil {
        return err
    }

    if commandTag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return nil
}
