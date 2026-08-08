package products

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"architecture-bricks/app/products/domain"
	"architecture-bricks/contract"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
	products domain.ProductRepository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
	repository, err := NewProductRepository(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	return &Service{products: repository}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
	product, err := domain.NewProduct(params.ProductID, params.UserID, params.Name, params.Category, params.Description, params.Price, params.Quantity, params.LowStockThreshold, params.RequirePriceQuantity, params.IdempotencyKey)
	if err != nil {
		return mapProductError(err)
	}

	product.AutoRejectIfFraudulent()

	autoApproved := product.ShouldAutoApprove() && product.Status() != "rejected"
	if autoApproved {
		product.AutoApprove()
	}

	if err := s.products.Create(ctx, product); err != nil {
		return mapProductError(err)
	}

	if err := s.products.SaveEvent(ctx, product.ID(), domain.NewEvent(
		domain.EventProductCreated, "", product.Name(), "", "",
	)); err != nil {
		return err
	}

	if autoApproved {
		if err := s.products.SaveEvent(ctx, product.ID(), domain.NewEvent(
			domain.EventProductAutoApproved, "", product.Name(), domain.ApproveReasonAuto, "",
		)); err != nil {
			return err
		}
	}

	return nil
}

func mapProductError(err error) error {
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
	case errors.Is(err, domain.ErrProductNotDeleted):
		return contract.ErrProductNotDeleted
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
	case errors.Is(err, domain.ErrProductCannotBeApproved):
		return contract.ErrProductCannotBeApproved
	default:
		return err
	}
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
	product, err := s.products.FindByID(ctx, params.ProductID)
	if err != nil {
		return mapProductError(err)
	}

	if err := product.ApplyUpdate(params.Name, params.NewCategory, params.NewPrice, params.NewQuantity, params.NewDescription); err != nil {
		return mapProductError(err)
	}

	if err := s.products.Update(ctx, product); err != nil {
		return mapProductError(err)
	}

	if err := s.products.SaveEvent(ctx, product.ID(), domain.NewEvent(
		domain.EventProductUpdated, "", product.Name(), "", "",
	)); err != nil {
		return err
	}

	return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
	product, err := s.products.FindByID(ctx, params.ProductID)
	if err != nil {
		return mapProductError(err)
	}

	if err := product.ChangePrice(params.Price); err != nil {
		return mapProductError(err)
	}

	if err := s.products.Update(ctx, product); err != nil {
		return mapProductError(err)
	}

	if err := s.products.SaveEvent(ctx, product.ID(), domain.NewEvent(
		domain.EventProductPriceChanged, "", "", "", "",
	).WithPrice(product.Price())); err != nil {
		return err
	}

	return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
	product, err := s.products.FindByID(ctx, params.ProductID)
	if err != nil {
		return mapProductError(err)
	}

	if err := product.ChangeQuantity(params.Quantity); err != nil {
		return mapProductError(err)
	}

	if err := s.products.Update(ctx, product); err != nil {
		return mapProductError(err)
	}

	if err := s.products.SaveEvent(ctx, product.ID(), domain.NewEvent(
		domain.EventProductQuantityChanged, "", "", "", "",
	).WithQuantity(product.Quantity())); err != nil {
		return err
	}

	return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
	product, err := s.products.FindByID(ctx, params.ProductID)
	if err != nil {
		return mapProductError(err)
	}

	if err := product.Approve(params.ModeratorID, params.Reason); err != nil {
		return mapProductError(err)
	}

	if err := s.products.Update(ctx, product); err != nil {
		return mapProductError(err)
	}

	if err := s.products.SaveEvent(ctx, product.ID(), domain.NewEvent(
		domain.EventProductApproved, params.ModeratorID, product.Name(), product.ApproveReason(), "",
	)); err != nil {
		return err
	}

	return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
	product, err := s.products.FindByID(ctx, params.ProductID)
	if err != nil {
		return mapProductError(err)
	}

	events, err := s.products.ListEvents(ctx, params.ProductID, domain.EventProductRejected, "", "")
	if err != nil {
		return mapProductError(err)
	}

	if err := product.Reject(params.ModeratorID, params.Reason, len(events)); err != nil {
		return mapProductError(err)
	}

	if err := s.products.Update(ctx, product); err != nil {
		return mapProductError(err)
	}

	if err := s.products.SaveEvent(ctx, product.ID(), domain.NewEvent(
		domain.EventProductRejected, params.ModeratorID, product.Name(), "", product.RejectionReason(),
	)); err != nil {
		return err
	}

	return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
	product, err := s.products.FindByID(ctx, params.ProductID)
	if err != nil {
		return mapProductError(err)
	}

	if err := product.Delete(); err != nil {
		return mapProductError(err)
	}

	if err := s.products.Update(ctx, product); err != nil {
		return mapProductError(err)
	}

	if err := s.products.SaveEvent(ctx, product.ID(), domain.NewEvent(
		domain.EventProductDeleted, "", product.Name(), "", "",
	).WithReason(params.Reason)); err != nil {
		return err
	}

	return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
	product, err := s.products.FindByID(ctx, params.ProductID)
	if err != nil {
		return mapProductError(err)
	}

	if err := product.Restore(); err != nil {
		return mapProductError(err)
	}

	if err := s.products.Update(ctx, product); err != nil {
		return mapProductError(err)
	}

	return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
	product, err := s.products.FindByID(ctx, params.ProductID)
	if err != nil {
		return mapProductError(err)
	}

	if err := product.Block(); err != nil {
		return mapProductError(err)
	}

	if err := s.products.Update(ctx, product); err != nil {
		return mapProductError(err)
	}

	if err := s.products.SaveEvent(ctx, product.ID(), domain.NewEvent(
		domain.EventProductBlocked, params.ModeratorID, product.Name(), "", "",
	).WithReason(params.Reason)); err != nil {
		return err
	}

	return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
	product, err := s.products.FindByID(ctx, params.ProductID)
	if err != nil {
		return mapProductError(err)
	}

	if err := product.Unblock(); err != nil {
		return mapProductError(err)
	}

	if err := s.products.Update(ctx, product); err != nil {
		return mapProductError(err)
	}

	return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
	product, err := s.products.FindByID(ctx, params.ProductID)
	if err != nil {
		return contract.Product{}, mapProductError(err)
	}

	return contract.Product{
		ID:                product.ID(),
		Name:              product.Name(),
		UserID:            product.UserID(),
		Status:            contract.ProductStatus(product.Status()),
		Category:          product.Category(),
		Description:       product.Description(),
		Price:             product.Price(),
		Quantity:          product.Quantity(),
		LowStockThreshold: product.LowStockThreshold(),
		ApproveReason:     contract.ProductApproveReason(product.ApproveReason()),
		RejectionReason:   contract.ProductRejectionReason(product.RejectionReason()),
		CreatedAt:         s.createdAtIfRequested(product, params.IncludeTimestamps),
		UpdatedAt:         s.updatedAtIfRequested(product, params.IncludeTimestamps),
	}, nil
}

func (s *Service) createdAtIfRequested(product *domain.Product, include bool) string {
	if include {
		return product.CreatedAt()
	}

	return ""
}

func (s *Service) updatedAtIfRequested(product *domain.Product, include bool) string {
	if include {
		return product.UpdatedAt()
	}

	return ""
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
	if params.Limit > 0 {
		offset := uint64(0)
		if params.Page > 0 {
			offset = (params.Page - 1) * params.Limit
		}

		products, err := s.products.ListByStatusPaged(ctx, "pending", params.Limit, offset)
		if err != nil {
			return nil, mapProductError(err)
		}

		return s.toContractProducts(products), nil
	}

	return s.listProductsByStatus(ctx, "pending")
}

func (s *Service) listProductsByStatus(ctx context.Context, status string) ([]contract.Product, error) {
	products, err := s.products.ListByStatus(ctx, status)
	if err != nil {
		return nil, mapProductError(err)
	}

	return s.toContractProducts(products), nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
	return s.listProductsByStatus(ctx, "rejected")
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
	products, err := s.products.ListFiltered(ctx, string(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
	if err != nil {
		return nil, mapProductError(err)
	}

	return s.toContractProducts(products), nil
}

func (s *Service) toContractProducts(products []*domain.Product) []contract.Product {
	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, contract.Product{
			ID:                product.ID(),
			Name:              product.Name(),
			UserID:            product.UserID(),
			Status:            contract.ProductStatus(product.Status()),
			Category:          product.Category(),
			Description:       product.Description(),
			Price:             product.Price(),
			Quantity:          product.Quantity(),
			LowStockThreshold: product.LowStockThreshold(),
			ApproveReason:     contract.ProductApproveReason(product.ApproveReason()),
			RejectionReason:   contract.ProductRejectionReason(product.RejectionReason()),
		})
	}

	return result
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
	products, err := s.products.Search(ctx, params.Query, params.SearchIn)
	if err != nil {
		return nil, mapProductError(err)
	}

	return s.toContractProducts(products), nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return nil, contract.ErrInvalidProductID
	}

	events, err := s.products.ListEvents(ctx, params.ProductID, string(params.EventType), params.DateFrom, params.DateTo)
	if err != nil {
		return nil, mapProductError(err)
	}

	rows := make([]contract.ProductHistoryRow, 0, len(events))
	for _, event := range events {
		row := contract.ProductHistoryRow{
			ID:              event.ID(),
			Event:           contract.ProductEvent(event.EventType()),
			ModeratorID:     event.ModeratorID(),
			Name:            event.Name(),
			ApproveReason:   contract.ProductApproveReason(event.ApproveReason()),
			RejectionReason: contract.ProductRejectionReason(event.RejectionReason()),
			Price:           event.Price(),
			Quantity:        event.Quantity(),
			Reason:          event.Reason(),
		}

		if event.EventType() == domain.EventProductQuantityChanged {
			row.ID = ""
		}

		if event.EventType() == domain.EventProductPriceChanged {
			row.ID = ""
		}

		rows = append(rows, row)
	}

	return rows, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
	stats, err := s.products.ModerationStatistics(ctx, params.DateFrom, params.DateTo)
	if err != nil {
		return contract.ModerationStats{}, mapProductError(err)
	}

	return contract.ModerationStats{
		PeriodStart:   params.DateFrom,
		PeriodEnd:     params.DateTo,
		TotalCreated:  stats.TotalCreated,
		TotalApproved: stats.TotalApproved,
		TotalRejected: stats.TotalRejected,
		ByModerator:   s.mapModeratorStats(stats.ByModerator),
	}, nil
}

func (s *Service) mapModeratorStats(stats []domain.ModeratorStat) []contract.ModeratorStat {
	result := make([]contract.ModeratorStat, 0, len(stats))
	for _, stat := range stats {
		result = append(result, contract.ModeratorStat{
			ModeratorID:    stat.ModeratorID,
			TotalApproved:  stat.TotalApproved,
			TotalRejected:  stat.TotalRejected,
			AvgTimeSeconds: stat.AvgTimeSeconds,
		})
	}

	return result
}
