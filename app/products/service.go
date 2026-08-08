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
	repository domain.Repository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	return &Service{
		repository: NewProductRepository(pool),
	}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
	product, err := domain.NewProduct(params.ProductID, params.UserID)
	if err != nil {
		return mapDomainError(err)
	}

	product.SetIdempotencyKey(params.IdempotencyKey)

	if err := product.Create(params.Name, params.Category, params.Description, params.Price, params.Quantity, params.LowStockThreshold, params.RequirePriceQuantity); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
	product, err := s.repository.GetByID(ctx, params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := product.UpdateExtended(params.Name, params.NewCategory, params.NewPrice, params.NewQuantity, params.NewDescription); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Update(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
	product, err := s.repository.GetByID(ctx, params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := product.UpdatePrice(params.Price); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Update(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
	product, err := s.repository.GetByID(ctx, params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := product.UpdateQuantity(params.Quantity); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Update(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
	product, err := s.repository.GetByID(ctx, params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := product.Approve(params.ModeratorID, params.Reason); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Update(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
	product, err := s.repository.GetByID(ctx, params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := product.Reject(params.ModeratorID, params.Reason, s.isRepeatRejection(ctx, params.ProductID)); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Update(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
	product, err := s.repository.GetByID(ctx, params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := product.Delete(params.Reason); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Update(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
	product, err := s.repository.GetByID(ctx, params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := product.Restore(); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Update(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
	product, err := s.repository.GetByID(ctx, params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := product.Block(params.ModeratorID, params.Reason); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Update(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
	product, err := s.repository.GetByID(ctx, params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := product.Unblock(params.ModeratorID); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Update(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
	product, err := s.repository.GetByID(ctx, params.ProductID)
	if err != nil {
		return contract.Product{}, mapDomainError(err)
	}

	result := toContractProduct(product)
	if params.IncludeTimestamps {
		result.CreatedAt = product.CreatedAt()
		result.UpdatedAt = product.UpdatedAt()
	}

	return result, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
	products, err := s.repository.ListPending(ctx, params.Page, params.Limit)
	if err != nil {
		return nil, mapDomainError(err)
	}

	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, toContractProduct(product))
	}

	return result, nil
}

func (s *Service) isRepeatRejection(ctx context.Context, productID string) bool {
	count, err := s.repository.CountRejections(ctx, productID)
	if err != nil {
		return false
	}

	return count >= 1
}

func toContractProduct(product *domain.Product) contract.Product {
	return contract.Product{
		ID:              product.ID(),
		Name:            product.Name(),
		UserID:          product.UserID(),
		Category:          product.Category(),
		Description:       product.Description(),
		Price:             product.Price(),
		Quantity:          product.Quantity(),
		LowStockThreshold: product.LowStockThreshold(),
		Status:            contract.ProductStatus(product.Status()),
		ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
		RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
	}
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
	products, err := s.repository.ListRejected(ctx)
	if err != nil {
		return nil, mapDomainError(err)
	}

	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, toContractProduct(product))
	}

	return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
	products, err := s.repository.List(ctx, domain.ProductStatus(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
	if err != nil {
		return nil, mapDomainError(err)
	}

	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, toContractProduct(product))
	}

	return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
	products, err := s.repository.Search(ctx, params.Query, params.SearchIn)
	if err != nil {
		return nil, mapDomainError(err)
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

	history, err := s.repository.History(ctx, params.ProductID, domain.ProductEvent(params.EventType), params.DateFrom, params.DateTo)
	if err != nil {
		return nil, mapDomainError(err)
	}

	result := make([]contract.ProductHistoryRow, 0, len(history))
	for _, row := range history {
		result = append(result, contract.ProductHistoryRow{
			ID:              row.ID,
			Event:           contract.ProductEvent(row.EventType),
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
	stats, err := s.repository.Statistics(ctx, params.DateFrom, params.DateTo)
	if err != nil {
		return contract.ModerationStats{}, mapDomainError(err)
	}

	result := contract.ModerationStats{
		PeriodStart:   params.DateFrom,
		PeriodEnd:     params.DateTo,
		TotalCreated:  stats.TotalCreated,
		TotalApproved: stats.TotalApproved,
		TotalRejected: stats.TotalRejected,
		ByModerator:   make([]contract.ModeratorStat, 0, len(stats.ByModerator)),
	}

	for _, m := range stats.ByModerator {
		result.ByModerator = append(result.ByModerator, contract.ModeratorStat{
			ModeratorID:    m.ModeratorID,
			TotalApproved:  m.TotalApproved,
			TotalRejected:  m.TotalRejected,
			AvgTimeSeconds: 0,
		})
	}

	return result, nil
}

func mapDomainError(err error) error {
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
	case errors.Is(err, domain.ErrProductCannotBeApproved):
		return contract.ErrProductCannotBeApproved
	case errors.Is(err, domain.ErrProductAlreadyRejected):
		return contract.ErrProductAlreadyRejected
	case errors.Is(err, domain.ErrProductAlreadyDeleted):
		return contract.ErrProductAlreadyDeleted
	case errors.Is(err, domain.ErrProductNotDeleted):
		return contract.ErrProductNotDeleted
	case errors.Is(err, domain.ErrProductAlreadyBlocked):
		return contract.ErrProductBlocked
	case errors.Is(err, domain.ErrProductNotBlocked):
		return contract.ErrProductNotBlocked
	case errors.Is(err, domain.ErrProductBlocked):
		return contract.ErrProductBlocked
	case errors.Is(err, domain.ErrProductPriceRequired):
		return contract.ErrProductPriceRequired
	case errors.Is(err, domain.ErrProductQuantityRequired):
		return contract.ErrProductQuantityRequired
	case errors.Is(err, domain.ErrProductNameTooLong):
		return contract.ErrProductNameTooLong
	case errors.Is(err, domain.ErrProductPriceExceeded):
		return contract.ErrProductPriceExceeded
	case errors.Is(err, domain.ErrSelfModeration):
		return contract.ErrSelfModeration
	case errors.Is(err, domain.ErrRejectReasonTooShort):
		return contract.ErrRejectReasonTooShort
	case errors.Is(err, domain.ErrSecondRejectReasonTooShort):
		return contract.ErrSecondRejectReasonTooShort
	case errors.Is(err, domain.ErrInvalidModeratorID):
		return contract.ErrInvalidUserID
	default:
		return err
	}
}
