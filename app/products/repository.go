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
    var product contract.Product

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
               description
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
    )
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.Product{}, contract.ErrProductNotFound
    }
    if err != nil {
        return contract.Product{}, err
    }

    return product, nil
}
