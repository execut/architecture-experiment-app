package products

import (
    "context"
    "encoding/json"
    "errors"

    "architecture-bricks/app/products/domain"
    eventsdomain "architecture-bricks/pkg/optimistic-locking/business-events/domain"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.Repository = (*repository)(nil)

type repository struct {
    pool *pgxpool.Pool
}

func newRepository(pool *pgxpool.Pool) *repository {
    return &repository{pool: pool}
}

func (r *repository) Load(ctx context.Context, product *domain.Product) error {
    var (
        id            string
        userID        string
        name          string
        status        domain.ProductStatus
        approveReason domain.ProductApproveReason
        rejectionReason domain.ProductRejectionReason
        version       int64
    )

    err := r.pool.QueryRow(ctx,
        `SELECT id, user_id, name, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE id = $1`,
        product.ID(),
    ).Scan(&id, &userID, &name, &status, &approveReason, &rejectionReason, &version)
    if errors.Is(err, pgx.ErrNoRows) {
        return domain.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    product.AddAndApplyEvent(eventsdomain.NewEvent(version, domain.ProductLoaded{
        ID:              id,
        UserID:          userID,
        Name:            name,
        Status:          status,
        ApproveReason:   approveReason,
        RejectionReason: rejectionReason,
    }))
    product.CleanEventList()

    return nil
}

func (r *repository) Save(ctx context.Context, product *domain.Product) error {
    for _, event := range product.EventList() {
        switch e := event.Payload().(type) {
        case domain.ProductCreated:
            if err := r.saveCreatedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductUpdated:
            if err := r.saveUpdatedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductApproved:
            if err := r.saveApprovedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        case domain.ProductRejected:
            if err := r.saveRejectedProduct(ctx, e, event.Version()); err != nil {
                return err
            }
        }
    }

    product.CleanEventList()

    return nil
}

func (r *repository) saveCreatedProduct(
    ctx context.Context,
    event domain.ProductCreated,
    version int64,
) error {
    _, err := r.pool.Exec(ctx,
        `INSERT INTO product (id, name, user_id, status, version) VALUES ($1, $2, $3, 'pending', $4)`,
        event.ID, event.Name, event.UserID, version,
    )
    if err != nil {
        return r.mapSaveError(err)
    }

    return r.saveEvent(ctx, event.ID, "product_created", event)
}

func (r *repository) saveEvent(
    ctx context.Context,
    entryID string,
    eventName string,
    payload interface{},
) error {
    payloadJSON, err := json.Marshal(payload)
    if err != nil {
        return err
    }

    _, err = r.pool.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), entryID, eventName, payloadJSON,
    )

    return err
}

func (r *repository) saveUpdatedProduct(
    ctx context.Context,
    event domain.ProductUpdated,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET name = $1, user_id = $2, version = version + 1 WHERE id = $3 AND version = $4`,
        event.Name, event.UserID, event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_updated", event)
}

func (r *repository) saveApprovedProduct(
    ctx context.Context,
    event domain.ProductApproved,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = 'approved', approve_reason = $1, version = version + 1 WHERE id = $2 AND version = $3`,
        string(event.Reason), event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_approved", event)
}

func (r *repository) saveRejectedProduct(
    ctx context.Context,
    event domain.ProductRejected,
    version int64,
) error {
    tag, err := r.pool.Exec(ctx,
        `UPDATE product SET status = 'rejected', rejection_reason = $1, version = version + 1 WHERE id = $2 AND version = $3`,
        string(event.Reason), event.ID, version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return r.saveEvent(ctx, event.ID, "product_rejected", event)
}

func (r *repository) mapSaveError(err error) error {
    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) && pgErr.Code == "23505" {
        return domain.ErrProductAlreadyExists
    }

    return err
}
