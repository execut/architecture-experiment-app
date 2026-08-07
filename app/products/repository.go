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
    for _, event := range product.EventList() {
        switch event.Payload().(type) {
        case domain.ProductCreated:
            if err := r.insertProduct(ctx, product); err != nil {
                return err
            }
        case domain.ProductUpdated:
            if err := r.updateProduct(ctx, product, event); err != nil {
                return err
            }
        }

        if err := r.writeEvent(ctx, product.ID(), event); err != nil {
            return err
        }
    }

    product.CleanEventList()

    return nil
}

func (r *ProductRepository) insertProduct(ctx context.Context, product *domain.Product) error {
    _, err := r.conn.Exec(ctx, `INSERT INTO product (id, name, user_id, status, version) VALUES ($1, $2, $3, $4, $5)`,
        product.ID(), product.Name(), product.UserID(), product.Status(), product.Version())
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return domain.ErrProductAlreadyExists
        }

        return err
    }

    return nil
}

func (r *ProductRepository) updateProduct(ctx context.Context, product *domain.Product, event eventdomain.Event) error {
    tag, err := r.conn.Exec(ctx,
        `UPDATE product SET name = $1, status = $2, approve_reason = $3, rejection_reason = $4, version = version + 1 WHERE id = $5 AND version = $6`,
        product.Name(), product.Status(), product.ApproveReason(), product.RejectionReason(), product.ID(), event.Version()-1)
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return nil
}

func (r *ProductRepository) writeEvent(ctx context.Context, entryID string, event eventdomain.Event) error {
    payload, err := json.Marshal(event.Payload())
    if err != nil {
        return err
    }

    _, err = r.conn.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), entryID, eventType(event.Payload()), payload)

    return err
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
    case domain.ProductUpdated:
        return "product_updated"
    case domain.ProductApproved:
        return "product_approved"
    case domain.ProductRejected:
        return "product_rejected"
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
    case "product_updated":
        var p domain.ProductUpdated
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_approved":
        var p domain.ProductApproved
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    case "product_rejected":
        var p domain.ProductRejected
        if err := json.Unmarshal(payload, &p); err != nil {
            return eventdomain.Event{}, err
        }

        return eventdomain.NewEvent(version, p), nil
    default:
        return eventdomain.Event{}, fmt.Errorf("unknown event type %q", eventType)
    }
}
