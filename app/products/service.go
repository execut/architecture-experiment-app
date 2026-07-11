package products

import (
    "context"

    "architecture-bricks/contract"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    return &Service{}, nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    return nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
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
