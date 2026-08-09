package products

import (
    "context"
    "encoding/json"
    "errors"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"

    pevent "architecture-bricks/pkg/optimistic-locking/business-events/domain"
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
    events := product.EventList()
    if len(events) == 0 {
        return r.writeEvents(ctx, product)
    }

    if _, ok := events[len(events)-1].Payload().(domain.ProductCreated); ok {
        return r.insert(ctx, product)
    }

    return r.update(ctx, product)
}

func (r *ProductRepository) update(ctx context.Context, product *domain.Product) error {
    newVersion := product.Version()

    tag, err := r.pool.Exec(ctx, `
        UPDATE product SET name = $2, status = $3, approve_reason = $4, rejection_reason = $5, version = $6
        WHERE id = $1 AND version = $7`,
        product.ID().String(),
        product.Name(),
        string(product.Status()),
        string(product.ApproveReason()),
        string(product.RejectionReason()),
        newVersion,
        newVersion-1,
    )
    if err != nil {
        return err
    }

    if tag.RowsAffected() > 0 {
        return r.writeEvents(ctx, product)
    }

    var exists bool
    if err := r.pool.QueryRow(ctx, `
        SELECT EXISTS(SELECT 1 FROM product WHERE id = $1)`,
        product.ID().String(),
    ).Scan(&exists); err != nil {
        return err
    }

    if exists {
        return contract.ErrProductAlreadyChanged
    }

    return contract.ErrProductNotFound
}

func (r *ProductRepository) insert(ctx context.Context, product *domain.Product) error {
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

    return r.writeEvents(ctx, product)
}

func (r *ProductRepository) writeEvents(ctx context.Context, product *domain.Product) error {
    for _, event := range product.EventList() {
        payload, err := json.Marshal(event.Payload())
        if err != nil {
            return err
        }

        eventName := "product_updated"
        switch event.Payload().(type) {
        case domain.ProductCreated:
            eventName = "product_created"
        case domain.ProductApproved:
            eventName = "product_approved"
        case domain.ProductRejected:
            eventName = "product_rejected"
        }

        if _, err := r.pool.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload)
            VALUES ($1, $2, $3, $4)`,
            uuid.NewString(),
            product.ID().String(),
            eventName,
            payload,
        ); err != nil {
            return err
        }
    }

    product.CleanEventList()

    return nil
}

func (r *ProductRepository) Load(ctx context.Context, product *domain.Product) error {
    var name string
    var userID string
    var status string
    var approveReason string
    var rejectionReason string
    var version int64

    err := r.pool.QueryRow(ctx, `
        SELECT name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version
        FROM product
        WHERE id = $1`,
        product.ID().String(),
    ).Scan(&name, &userID, &status, &approveReason, &rejectionReason, &version)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    uid, err := domain.NewUserID(userID)
    if err != nil {
        return err
    }

    product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductCreated{
        UserID: uid,
        Name:   name,
    }))

    switch domain.ProductStatus(status) {
    case domain.ProductStatusApproved:
        product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductApproved{
            ApproveReason: domain.ProductApproveReason(approveReason),
        }))
    case domain.ProductStatusRejected:
        product.AddAndApplyEvent(pevent.NewEvent(version, domain.ProductRejected{
            RejectionReason: domain.ProductRejectionReason(rejectionReason),
        }))
    }

    product.CleanEventList()

    return nil
}
