package products

import (
	"context"
	"errors"

	"architecture-bricks/app/products/domain"
	"architecture-bricks/contract"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
	productRepository domain.Repository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
	conn, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	return &Service{
		productRepository: NewProductRepository(conn),
	}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
	if params.IdempotencyKey != "" {
		exists, err := s.productRepository.ExistsByKey(ctx, params.IdempotencyKey)
		if err != nil {
			return mapError(err)
		}
		if exists {
			return nil
		}
	}

	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapError(err)
	}

	err = product.Create(params.Name, params.UserID, params.Category, params.Price, params.Quantity, params.LowStockThreshold, params.RequirePriceQuantity, params.Description, params.IdempotencyKey)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Save(ctx, product)
	if err != nil {
		return mapError(err)
	}

	return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Load(ctx, product)
	if err != nil {
		return mapError(err)
	}

	err = product.Update(params.Name, params.NewCategory, params.NewPrice, params.NewQuantity, params.NewDescription)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Save(ctx, product)
	if err != nil {
		return mapError(err)
	}

	return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Load(ctx, product)
	if err != nil {
		return mapError(err)
	}

	err = product.UpdatePrice(params.Price)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Save(ctx, product)
	if err != nil {
		return mapError(err)
	}

	return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Load(ctx, product)
	if err != nil {
		return mapError(err)
	}

	err = product.UpdateQuantity(params.Quantity)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Save(ctx, product)
	if err != nil {
		return mapError(err)
	}

	return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Load(ctx, product)
	if err != nil {
		return mapError(err)
	}

	err = product.Approve(params.ModeratorID, params.Reason)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Save(ctx, product)
	if err != nil {
		return mapError(err)
	}

	return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Load(ctx, product)
	if err != nil {
		return mapError(err)
	}

	err = product.Reject(params.ModeratorID, params.Reason)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Save(ctx, product)
	if err != nil {
		return mapError(err)
	}

	return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Load(ctx, product)
	if err != nil {
		return mapError(err)
	}

	err = product.Delete(params.Reason)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Save(ctx, product)
	if err != nil {
		return mapError(err)
	}

	return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Load(ctx, product)
	if err != nil {
		return mapError(err)
	}

	err = product.Restore()
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Save(ctx, product)
	if err != nil {
		return mapError(err)
	}

	return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Load(ctx, product)
	if err != nil {
		return mapError(err)
	}

	err = product.Block(params.ModeratorID, params.Reason)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Save(ctx, product)
	if err != nil {
		return mapError(err)
	}

	return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Load(ctx, product)
	if err != nil {
		return mapError(err)
	}

	err = product.Unblock(params.ModeratorID)
	if err != nil {
		return mapError(err)
	}

	err = s.productRepository.Save(ctx, product)
	if err != nil {
		return mapError(err)
	}

	return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return contract.Product{}, mapError(err)
	}

	err = s.productRepository.Load(ctx, product)
	if err != nil {
		return contract.Product{}, mapError(err)
	}

	result := toContractProduct(product)

	if params.IncludeTimestamps {
		createdAt, updatedAt, err := s.productRepository.Timestamps(ctx, product.ID())
		if err != nil {
			return contract.Product{}, mapError(err)
		}

		result.CreatedAt = createdAt
		result.UpdatedAt = updatedAt
	}

	return result, nil
}

func toContractProduct(product *domain.Product) contract.Product {
	return contract.Product{
		ID:                product.ID(),
		Name:              product.Name(),
		UserID:            product.UserID(),
		Status:            contract.ProductStatus(product.Status()),
		Category:          product.Category(),
		Price:             product.Price(),
		Quantity:          product.Quantity(),
		LowStockThreshold: product.LowStockThreshold(),
		Description:       product.Description(),
		ApproveReason:     contract.ProductApproveReason(product.ApproveReason()),
		RejectionReason:   contract.ProductRejectionReason(product.RejectionReason()),
	}
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
	products, err := s.productRepository.Pending(ctx, params.Page, params.Limit)
	if err != nil {
		return nil, mapError(err)
	}

	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, toContractProduct(product))
	}

	return result, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
	products, err := s.productRepository.Rejected(ctx)
	if err != nil {
		return nil, mapError(err)
	}

	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, toContractProduct(product))
	}

	return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
	products, err := s.productRepository.List(ctx, string(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
	if err != nil {
		return nil, mapError(err)
	}

	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, toContractProduct(product))
	}

	return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
	products, err := s.productRepository.Search(ctx, params.Query, params.SearchIn)
	if err != nil {
		return nil, mapError(err)
	}

	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, toContractProduct(product))
	}

	return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return nil, contract.ErrInvalidProductID
	}

	rows, err := s.productRepository.History(ctx, params.ProductID, string(params.EventType), params.DateFrom, params.DateTo)
	if err != nil {
		return nil, mapError(err)
	}

	result := make([]contract.ProductHistoryRow, 0, len(rows))
	for _, row := range rows {
		result = append(result, contract.ProductHistoryRow{
			ID:              row.ID,
			Event:           contract.ProductEvent(row.Event),
			ModeratorID:     row.ModeratorID,
			Name:            row.Name,
			ApproveReason:   contract.ProductApproveReason(row.ApproveReason),
			RejectionReason: contract.ProductRejectionReason(row.RejectionReason),
			Quantity:        row.Quantity,
			Price:           row.Price,
			Reason:          row.Reason,
		})
	}

	return result, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
	stats, err := s.productRepository.ModerationStatistics(ctx, params.DateFrom, params.DateTo)
	if err != nil {
		return contract.ModerationStats{}, mapError(err)
	}

	result := contract.ModerationStats{
		PeriodStart:   params.DateFrom,
		PeriodEnd:     params.DateTo,
		TotalCreated:  stats.TotalCreated,
		TotalApproved: stats.TotalApproved,
		TotalRejected: stats.TotalRejected,
	}

	for _, m := range stats.ByModerator {
		result.ByModerator = append(result.ByModerator, contract.ModeratorStat{
			ModeratorID:    m.ModeratorID,
			TotalApproved:  m.TotalApproved,
			TotalRejected:  m.TotalRejected,
			AvgTimeSeconds: m.AvgTimeSeconds,
		})
	}

	return result, nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidProductID):
		return contract.ErrInvalidProductID
	case errors.Is(err, domain.ErrInvalidUserID):
		return contract.ErrInvalidUserID
	case errors.Is(err, domain.ErrProductNameRequired):
		return contract.ErrProductNameRequired
	case errors.Is(err, domain.ErrProductAlreadyExists):
		return contract.ErrProductAlreadyExists
	case errors.Is(err, domain.ErrProductNotFound):
		return contract.ErrProductNotFound
	case errors.Is(err, domain.ErrProductNameNotChanged):
		return contract.ErrProductNameNotChanged
	case errors.Is(err, domain.ErrProductAlreadyChanged):
		return contract.ErrProductAlreadyChanged
	case errors.Is(err, domain.ErrProductAlreadyApproved):
		return contract.ErrProductAlreadyApproved
	case errors.Is(err, domain.ErrProductAlreadyRejected):
		return contract.ErrProductAlreadyRejected
	case errors.Is(err, domain.ErrProductAlreadyDeleted):
		return contract.ErrProductAlreadyDeleted
	case errors.Is(err, domain.ErrProductPriceRequired):
		return contract.ErrProductPriceRequired
	case errors.Is(err, domain.ErrProductQuantityRequired):
		return contract.ErrProductQuantityRequired
	case errors.Is(err, domain.ErrProductNameTooLong):
		return contract.ErrProductNameTooLong
	case errors.Is(err, domain.ErrProductNameInvalidChars):
		return contract.ErrProductNameInvalidChars
	case errors.Is(err, domain.ErrProductPriceExceeded):
		return contract.ErrProductPriceExceeded
	case errors.Is(err, domain.ErrSelfModeration):
		return contract.ErrSelfModeration
	case errors.Is(err, domain.ErrRejectReasonTooShort):
		return contract.ErrRejectReasonTooShort
	case errors.Is(err, domain.ErrProductBlocked):
		return contract.ErrProductBlocked
	case errors.Is(err, domain.ErrSecondRejectReasonTooShort):
		return contract.ErrSecondRejectReasonTooShort
	case errors.Is(err, domain.ErrProductCannotBeApproved):
		return contract.ErrProductCannotBeApproved
	default:
		return err
	}
}
