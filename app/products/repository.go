package products

import (
    "context"
    "encoding/json"
    "errors"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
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
        `INSERT INTO product (id, name, user_id, status, approve_reason, version) VALUES ($1, $2, $3, $4, $5, $6)`,
        product.ID,
        product.Name,
        product.UserID,
        product.Status,
        product.ApproveReason,
        product.Version,
    )
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return domain.ErrProductAlreadyExists
        }

        return err
    }

    if err := r.addEvent(ctx, product.ID, domain.EventProductCreated, eventPayload{Name: product.Name}); err != nil {
        return err
    }

    if product.ApproveReason == domain.ProductApproveReasonAuto {
        if err := r.addEvent(ctx, product.ID, domain.EventProductAutoApproved, eventPayload{
            Name:          product.Name,
            ApproveReason: string(product.ApproveReason),
        }); err != nil {
            return err
        }
    }

    return nil
}

type eventPayload struct {
    Name          string `json:"name"`
    ApproveReason string `json:"approve_reason"`
}

func (r *ProductRepository) addEvent(ctx context.Context, productID string, event domain.ProductEventType, payload eventPayload) error {
    payloadJSON, err := json.Marshal(payload)
    if err != nil {
        return err
    }

    _, err = r.pool.Exec(
        ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(),
        productID,
        string(event),
        payloadJSON,
    )

    return err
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

func (r *ProductRepository) LoadEvents(ctx context.Context, productID string) ([]domain.ProductEvent, error) {
    rows, err := r.pool.Query(
        ctx,
        `SELECT event, payload FROM event WHERE entry_id = $1 ORDER BY created_at`,
        productID,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var events []domain.ProductEvent
    for rows.Next() {
        var eventType domain.ProductEventType
        var payloadJSON []byte
        if err := rows.Scan(&eventType, &payloadJSON); err != nil {
            return nil, err
        }

        var payload eventPayload
        if err := json.Unmarshal(payloadJSON, &payload); err != nil {
            return nil, err
        }

        events = append(events, domain.ProductEvent{
            Event:         eventType,
            Name:          payload.Name,
            ApproveReason: domain.ProductApproveReason(payload.ApproveReason),
        })
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return events, nil
}
