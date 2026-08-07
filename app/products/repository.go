package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"

    "architecture-bricks/app/products/domain"
    eventdomain "architecture-bricks/pkg/optimistic-locking/business-events/domain"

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

func (r *ProductRepository) Load(ctx context.Context, product *domain.Product) error {
    rows, err := r.conn.Query(ctx, `SELECT event, payload FROM event WHERE entry_id = $1 ORDER BY created_at`, product.ID())
    if err != nil {
        return err
    }
    defer rows.Close()

    found := false
    version := int64(1)
    for rows.Next() {
        found = true

        var eventType string
        var payload []byte
        if err := rows.Scan(&eventType, &payload); err != nil {
            return err
        }

        event, err := decodeEvent(eventType, payload, version)
        if err != nil {
            return err
        }

        product.AddAndApplyEvent(event)
        version++
    }
    if err := rows.Err(); err != nil {
        return err
    }

    if !found {
        return domain.ErrProductNotFound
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

func decodeEvent(eventType string, payload []byte, version int64) (eventdomain.Event, error) {
    switch eventType {
    case "product_created":
        var p domain.ProductCreated
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    default:
        return eventdomain.Event{}, fmt.Errorf("unknown event type %q", eventType)
    }
}
