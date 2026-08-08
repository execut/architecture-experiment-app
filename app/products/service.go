package products

import (
	"context"

	"architecture-bricks/app/products/domain"
	"architecture-bricks/contract"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
	repository domain.Repository
	mapper     ErrorMapper
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
	conn, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	return &Service{
		repository: NewProductRepository(conn),
		mapper:     ErrorMapper{},
	}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	userID, err := domain.NewUserID(params.UserID)
	if err != nil {
		return s.mapper.Map(err)
	}

	name, err := domain.NewName(params.Name)
	if err != nil {
		return s.mapper.Map(err)
	}

	product := domain.NewProduct(productID)
	product.Create(name, userID)

	if err := s.repository.Create(ctx, product); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
	id, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	name, err := domain.NewName(params.Name)
	if err != nil {
		return s.mapper.Map(err)
	}

	product, err := s.repository.Load(ctx, id)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := product.UpdateName(name); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return s.mapper.Map(err)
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
	id, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	moderatorID, err := domain.NewUserID(params.ModeratorID)
	if err != nil {
		return s.mapper.Map(err)
	}

	product, err := s.repository.Load(ctx, id)
	if err != nil {
		return s.mapper.Map(err)
	}

	product.Approve(moderatorID)

	if err := s.repository.Save(ctx, product); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
	id, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	moderatorID, err := domain.NewUserID(params.ModeratorID)
	if err != nil {
		return s.mapper.Map(err)
	}

	product, err := s.repository.Load(ctx, id)
	if err != nil {
		return s.mapper.Map(err)
	}

	product.Reject(moderatorID)

	if err := s.repository.Save(ctx, product); err != nil {
		return s.mapper.Map(err)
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
	id, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.Product{}, s.mapper.Map(err)
	}

	product, err := s.repository.Load(ctx, id)
	if err != nil {
		return contract.Product{}, s.mapper.Map(err)
	}

	return contract.Product{
		ID:              product.ID().String(),
		Name:            product.Name().String(),
		UserID:          product.UserID().String(),
		Status:          contract.ProductStatus(product.Status()),
		ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
		RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
	}, nil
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
