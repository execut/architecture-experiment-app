package products

import (
    "context"
    "encoding/json"
    "errors"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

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

func (r *ProductRepository) Save(ctx context.Context, product *domain.Product) error {
    _, err := r.pool.Exec(ctx, `
        INSERT INTO product (id, name, user_id, status, version)
        VALUES ($1, $2, $3, $4, $5)`,
        product.ID().String(),
        product.Name(),
        product.UserID().String(),
        string(product.Status()),
        product.Version(),
    )
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    for _, event := range product.EventList() {
        payload, err := json.Marshal(event.Payload())
        if err != nil {
            return err
        }

        if _, err := r.pool.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload)
            VALUES ($1, $2, $3, $4)`,
            uuid.NewString(),
            product.ID().String(),
            "product_created",
            payload,
        ); err != nil {
            return err
        }
    }

    product.CleanEventList()

    return nil
}
