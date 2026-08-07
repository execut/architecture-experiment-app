package products

import (
    "context"
    "encoding/json"
    "errors"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.Repository = (*ProductRepository)(nil)

type ProductRepository struct {
    conn *pgxpool.Pool
}

func NewProductRepository(conn *pgxpool.Pool) *ProductRepository {
    return &ProductRepository{conn: conn}
}

func (r *ProductRepository) Save(ctx context.Context, product *domain.Product) error {
    _, err := r.conn.Exec(ctx, `INSERT INTO product (id, name, user_id, status, version) VALUES ($1, $2, $3, $4, $5)`,
        product.ID(), product.Name(), product.UserID(), product.Status(), product.Version())
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return domain.ErrProductAlreadyExists
        }

        return err
    }

    for _, event := range product.EventList() {
        payload, err := json.Marshal(event.Payload())
        if err != nil {
            return err
        }

        _, err = r.conn.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
            uuid.NewString(), product.ID(), eventType(event.Payload()), payload)
        if err != nil {
            return err
        }
    }

    product.CleanEventList()

    return nil
}

func eventType(payload interface{}) string {
    switch payload.(type) {
    case domain.ProductCreated:
        return "product_created"
    default:
        return ""
    }
}
