package products

import (
    "context"
    "errors"

    "architecture-bricks/contract"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

type productRepository struct {
    pool *pgxpool.Pool
}

func newProductRepository(ctx context.Context, databaseURL string) (*productRepository, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &productRepository{pool: pool}, nil
}

func (r *productRepository) Create(ctx context.Context, product Product) error {
    _, err := r.pool.Exec(ctx, `
        INSERT INTO product (id, name, user_id, status, version)
        VALUES ($1, $2, $3, $4, $5)`,
        product.ID, product.Name, product.UserID, product.Status, product.Version)
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    return nil
}

func (r *productRepository) Get(ctx context.Context, productID string) (Product, error) {
    var product Product
    var approveReason *string
    var rejectionReason *string
    err := r.pool.QueryRow(ctx, `
        SELECT id, name, user_id, status, approve_reason, rejection_reason,
               category, price, quantity, low_stock_threshold, description, version
        FROM product
        WHERE id = $1`,
        productID,
    ).Scan(
        &product.ID,
        &product.Name,
        &product.UserID,
        &product.Status,
        &approveReason,
        &rejectionReason,
        &product.Category,
        &product.Price,
        &product.Quantity,
        &product.LowStockThreshold,
        &product.Description,
        &product.Version,
    )
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return Product{}, contract.ErrProductNotFound
        }

        return Product{}, err
    }

    if approveReason != nil {
        product.ApproveReason = contract.ProductApproveReason(*approveReason)
    }

    if rejectionReason != nil {
        product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
    }

    return product, nil
}

func (r *productRepository) Update(ctx context.Context, product Product) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET name = $2, status = $3, approve_reason = $4, rejection_reason = $5,
            category = $6, price = $7, quantity = $8, low_stock_threshold = $9,
            description = $10, version = version + 1
        WHERE id = $1 AND version = $11`,
        product.ID, product.Name, product.Status, product.ApproveReason, product.RejectionReason,
        product.Category, product.Price, product.Quantity, product.LowStockThreshold,
        product.Description, product.Version)
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}
