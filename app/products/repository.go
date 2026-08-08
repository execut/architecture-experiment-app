package products

import (
    "context"
    "errors"

    "architecture-bricks/contract"

    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
    pool *pgxpool.Pool
}

type CreateParams struct {
    ProductID string
    UserID    string
    Name      string
}

func NewProductRepository(ctx context.Context, databaseURL string) (*ProductRepository, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &ProductRepository{pool: pool}, nil
}

func (r *ProductRepository) Create(ctx context.Context, params CreateParams) error {
    _, err := r.pool.Exec(ctx,
        `INSERT INTO product (id, name, user_id) VALUES ($1, $2, $3)`,
        params.ProductID,
        params.Name,
        params.UserID,
    )
    if err != nil {
        if isUniqueViolation(err) {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    return nil
}

func isUniqueViolation(err error) bool {
    var pgErr *pgconn.PgError
    return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
