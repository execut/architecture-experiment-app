package products

import (
    "context"
    "errors"

    "architecture-bricks/app/products/domain"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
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

func (r *ProductRepository) Create(ctx context.Context, product *domain.Product) error {
    _, err := r.pool.Exec(ctx,
        `INSERT INTO product (id, user_id, name, version) VALUES ($1, $2, $3, $4)`,
        product.ID().String(),
        product.UserID().String(),
        product.Name(),
        product.Version(),
    )
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return domain.ErrProductAlreadyExists
        }

        return err
    }

    return nil
}

func (r *ProductRepository) Get(ctx context.Context, id domain.ProductID) (*domain.Product, error) {
    var productID string
    var userID string
    var name string
    var status string
    var approveReason *string
    var rejectionReason *string
    var version int

    err := r.pool.QueryRow(ctx, `
        SELECT id::text, user_id::text, name, status, approve_reason, rejection_reason, version
        FROM product
        WHERE id = $1
    `, id.String()).Scan(&productID, &userID, &name, &status, &approveReason, &rejectionReason, &version)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, domain.ErrProductNotFound
        }

        return nil, err
    }

    productIDVO, err := domain.NewProductID(productID)
    if err != nil {
        return nil, err
    }

    userIDVO, err := domain.NewUserID(userID)
    if err != nil {
        return nil, err
    }

    var approveReasonVal domain.ProductApproveReason
    if approveReason != nil {
        approveReasonVal = domain.ProductApproveReason(*approveReason)
    }

    var rejectionReasonVal domain.ProductRejectionReason
    if rejectionReason != nil {
        rejectionReasonVal = domain.ProductRejectionReason(*rejectionReason)
    }

    return domain.LoadProduct(productIDVO, userIDVO, name, domain.ProductStatus(status), approveReasonVal, rejectionReasonVal, version), nil
}

func (r *ProductRepository) Update(ctx context.Context, product *domain.Product) error {
    tag, err := r.pool.Exec(ctx, `
        UPDATE product
        SET name = $1, status = $2, approve_reason = $3, rejection_reason = $4, version = version + 1
        WHERE id = $5 AND version = $6
    `, product.Name(), string(product.Status()), string(product.ApproveReason()), string(product.RejectionReason()), product.ID().String(), product.Version())
    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    return nil
}
