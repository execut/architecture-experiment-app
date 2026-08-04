package products

import (
    "context"
    "errors"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

const pgUniqueViolationCode = "23505"

type ProductRepository struct {
    pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
    return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, productID, userID uuid.UUID, name string) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    _, err = tx.Exec(ctx, `
        INSERT INTO product (id, user_id, name, status)
        VALUES ($1, $2, $3, 'pending')
    `, productID, userID, name)
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductCreated), map[string]any{"name": name})
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) Get(ctx context.Context, productID uuid.UUID) (contract.Product, error) {
    product, _, err := r.GetWithVersion(ctx, productID)

    return product, err
}

func (r *ProductRepository) GetWithVersion(ctx context.Context, productID uuid.UUID) (contract.Product, int, error) {
    var product contract.Product
    var version int

    err := r.pool.QueryRow(ctx, `
        SELECT id,
               user_id,
               name,
               status,
               COALESCE(approve_reason, ''),
               COALESCE(rejection_reason, ''),
               category,
               price,
               quantity,
               low_stock_threshold,
               description,
               version
        FROM product
        WHERE id = $1
    `, productID).Scan(
        &product.ID,
        &product.UserID,
        &product.Name,
        &product.Status,
        &product.ApproveReason,
        &product.RejectionReason,
        &product.Category,
        &product.Price,
        &product.Quantity,
        &product.LowStockThreshold,
        &product.Description,
        &version,
    )
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.Product{}, 0, contract.ErrProductNotFound
    }
    if err != nil {
        return contract.Product{}, 0, err
    }

    return product, version, nil
}

func (r *ProductRepository) UpdateName(ctx context.Context, productID uuid.UUID, name string, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET name = $1, version = version + 1, updated_at = NOW()
        WHERE id = $2 AND version = $3
    `, name, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductUpdated), map[string]any{"name": name})
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) Approve(ctx context.Context, productID uuid.UUID, moderatorID uuid.UUID, name string, reason string, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = 'approved',
            approve_reason = $1,
            version = version + 1,
            updated_at = NOW()
        WHERE id = $2 AND version = $3
    `, reason, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductApproved), map[string]any{
        "name":           name,
        "approve_reason": reason,
        "moderator_id":   moderatorID,
    })
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *ProductRepository) Reject(ctx context.Context, productID uuid.UUID, moderatorID uuid.UUID, name string, reason string, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = 'rejected',
            rejection_reason = $1,
            version = version + 1,
            updated_at = NOW()
        WHERE id = $2 AND version = $3
    `, reason, productID, version)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)
    `, uuid.New(), productID, string(contract.EventProductRejected), map[string]any{
        "name":             name,
        "rejection_reason": reason,
        "moderator_id":     moderatorID,
    })
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}
