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

var _ contract.Application = (*Service)(nil)

type Service struct {
    pool *pgxpool.Pool
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{pool: pool}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    if params.Name == "" {
        return contract.ErrProductNameRequired
    }

    _, err := s.pool.Exec(ctx,
        `INSERT INTO product (id, name, user_id, status) VALUES ($1, $2, $3, 'pending')`,
        params.ProductID, params.Name, params.UserID,
    )
    if err != nil {
        if isUniqueViolation(err) {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    return nil
}

func isUniqueViolation(err error) bool {
    var pgErr *pgconn.PgError

    return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    var currentName string
    var version int

    err := s.pool.QueryRow(ctx,
        `SELECT name, version FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&currentName, &version)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    if currentName == params.Name {
        return contract.ErrProductNameNotChanged
    }

    tag, err := s.pool.Exec(ctx,
        `UPDATE product SET name = $1, version = version + 1, updated_at = NOW() WHERE id = $2 AND version = $3`,
        params.Name, params.ProductID, version,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    tag, err := s.pool.Exec(ctx,
        `UPDATE product SET status = 'approved', approve_reason = $1 WHERE id = $2`,
        contract.ProductApproveReasonModerator, params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    tag, err := s.pool.Exec(ctx,
        `UPDATE product SET status = 'rejected', rejection_reason = $1 WHERE id = $2`,
        contract.ProductRejectionReasonModerator, params.ProductID,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductNotFound
    }

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    var product contract.Product

    err := s.pool.QueryRow(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '') FROM product WHERE id = $1`,
        params.ProductID,
    ).Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &product.ApproveReason, &product.RejectionReason)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.Product{}, contract.ErrProductNotFound
    }
    if err != nil {
        return contract.Product{}, err
    }

    return product, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    return nil, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    return nil, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    return nil, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    return nil, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    return nil, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    return contract.ModerationStats{}, nil
}
