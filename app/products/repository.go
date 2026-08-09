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

func (r *productRepository) Get(ctx context.Context, productID string) (contract.Product, error) {
    var product contract.Product

    err := r.pool.QueryRow(ctx,
        `SELECT id, name, user_id, status FROM product WHERE id = $1`,
        productID,
    ).Scan(&product.ID, &product.Name, &product.UserID, &product.Status)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.Product{}, contract.ErrProductNotFound
        }

        return contract.Product{}, err
    }

    return product, nil
}
