package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"

    "architecture-bricks/app/products/domain"
    eventdomain "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.Repository = (*productRepository)(nil)

type productRepository struct {
    pool *pgxpool.Pool
}

func newProductRepository(pool *pgxpool.Pool) *productRepository {
    return &productRepository{pool: pool}
}

func (r *productRepository) Create(ctx context.Context, product *domain.Product) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return fmt.Errorf("begin transaction: %w", err)
    }

    defer func() {
        _ = tx.Rollback(ctx)
    }()

    _, err = tx.Exec(ctx, `
        INSERT INTO product (id, name, user_id, status, version)
        VALUES ($1, $2, $3, $4, $5)
    `, product.ID().String(), product.Name().Value(), product.UserID().String(), product.Status().String(), product.Version().Value())
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return domain.ErrProductAlreadyExists
        }

        return fmt.Errorf("insert product: %w", err)
    }

    for _, event := range product.EventList() {
        if err := insertEvent(ctx, tx, product.ID(), event); err != nil {
            return err
        }
    }

    if err := tx.Commit(ctx); err != nil {
        return fmt.Errorf("commit transaction: %w", err)
    }

    return nil
}

func insertEvent(ctx context.Context, tx pgx.Tx, productID domain.ProductID, event eventdomain.Event) error {
    var eventType string
    var payload any

    switch e := event.Payload().(type) {
    case domain.ProductCreated:
        eventType = "product_created"
        payload = map[string]any{
            "product_id": e.ProductID.String(),
            "user_id":    e.UserID.String(),
            "name":       e.Name.Value(),
            "status":     domain.StatusPending.String(),
        }
    default:
        return fmt.Errorf("unknown event type %T", event.Payload())
    }

    payloadJSON, err := json.Marshal(payload)
    if err != nil {
        return fmt.Errorf("marshal event payload: %w", err)
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.NewString(), productID.String(), eventType, payloadJSON)
    if err != nil {
        return fmt.Errorf("insert event: %w", err)
    }

    return nil
}
