package products

import (
	"context"
	"encoding/json"
	"errors"

	"architecture-bricks/contract"

	"github.com/google/uuid"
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

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO product (id, name, user_id, status, version) VALUES ($1, $2, $3, $4, $5)`,
		params.ProductID, params.Name, params.UserID, contract.ProductStatusPending, 1,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return contract.ErrProductAlreadyExists
		}

		return err
	}

	payload, err := json.Marshal(map[string]string{"name": params.Name})
	if err != nil {
		return err
	}

	eventID := uuid.NewString()
	_, err = tx.Exec(ctx,
		`INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
		eventID, params.ProductID, contract.EventProductCreated, payload,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
	return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
	return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
	return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
	return contract.Product{}, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
	return nil, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
	return nil, nil
}
