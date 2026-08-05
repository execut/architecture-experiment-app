package products

import (
	"context"
	"errors"
	"fmt"

	"architecture-bricks/app/products/domain"
	"architecture-bricks/contract"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

const maxPendingProducts = 4

type Service struct {
	pool       *pgxpool.Pool
	repository domain.Repository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()

		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &Service{
		pool:       pool,
		repository: newProductRepository(pool),
	}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	userID, err := domain.NewUserID(params.UserID)
	if err != nil {
		return mapDomainError(err)
	}

	name, err := domain.NewProductName(params.Name)
	if err != nil {
		return mapDomainError(err)
	}

	category, err := domain.NewProductCategory(params.Category)
	if err != nil {
		return mapDomainError(err)
	}

	price, err := domain.NewPrice(params.Price)
	if err != nil {
		return mapDomainError(err)
	}

	quantity, err := domain.NewQuantity(params.Quantity)
	if err != nil {
		return mapDomainError(err)
	}

	lowStockThreshold, err := domain.NewLowStockThreshold(params.LowStockThreshold)
	if err != nil {
		return mapDomainError(err)
	}

	description, err := domain.NewDescription(params.Description)
	if err != nil {
		return mapDomainError(err)
	}

	pendingCount, err := s.repository.CountPendingByUser(ctx, userID)
	if err != nil {
		return mapDomainError(err)
	}

	if pendingCount >= maxPendingProducts {
		return contract.ErrTooManyPendingProducts
	}

	product := domain.NewProduct(productID)
	if err := product.Create(userID, name, category, price, quantity, lowStockThreshold, params.RequirePriceQuantity, description); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Create(ctx, product, params.IdempotencyKey); err != nil {
		return mapDomainError(err)
	}

	return nil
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
	case errors.Is(err, domain.ErrProductAlreadyRejected):
		return contract.ErrProductAlreadyRejected
	case errors.Is(err, domain.ErrProductAlreadyDeleted):
		return contract.ErrProductAlreadyDeleted
	case errors.Is(err, domain.ErrProductNotDeleted):
		return contract.ErrProductNotDeleted
	case errors.Is(err, domain.ErrProductDeleted):
		return contract.ErrProductAlreadyDeleted
	case errors.Is(err, domain.ErrProductBlocked):
		return contract.ErrProductBlocked
	case errors.Is(err, domain.ErrProductNotBlocked):
		return contract.ErrProductNotBlocked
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
	case errors.Is(err, domain.ErrRejectReasonRequired):
		return contract.ErrRejectReasonRequired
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
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	name, err := domain.NewProductName(params.Name)
	if err != nil {
		return mapDomainError(err)
	}

	var category *domain.ProductCategory
	if params.NewCategory != nil {
		categoryVO, err := domain.NewProductCategory(*params.NewCategory)
		if err != nil {
			return mapDomainError(err)
		}
		category = &categoryVO
	}

	var price *domain.Price
	if params.NewPrice != nil {
		priceVO, err := domain.NewPrice(*params.NewPrice)
		if err != nil {
			return mapDomainError(err)
		}
		price = &priceVO
	}

	var quantity *domain.Quantity
	if params.NewQuantity != nil {
		quantityVO, err := domain.NewQuantity(*params.NewQuantity)
		if err != nil {
			return mapDomainError(err)
		}
		quantity = &quantityVO
	}

	var description *domain.Description
	if params.NewDescription != nil {
		descriptionVO, err := domain.NewDescription(*params.NewDescription)
		if err != nil {
			return mapDomainError(err)
		}
		description = &descriptionVO
	}

	product := domain.NewProduct(productID)
	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.UpdateInfo(name, category, price, quantity, description); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	price, err := domain.NewPrice(params.Price)
	if err != nil {
		return mapDomainError(err)
	}

	product := domain.NewProduct(productID)
	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.UpdatePrice(price); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	quantity, err := domain.NewQuantity(params.Quantity)
	if err != nil {
		return mapDomainError(err)
	}

	product := domain.NewProduct(productID)
	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.UpdateQuantity(quantity); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	moderatorID, err := domain.NewModeratorID(params.ModeratorID)
	if err != nil {
		return mapDomainError(err)
	}

	reason := params.Reason
	if reason == "" {
		reason = string(contract.ProductApproveReasonModerator)
	}

	approveReason, err := domain.NewApproveReason(reason)
	if err != nil {
		return mapDomainError(err)
	}

	product := domain.NewProduct(productID)
	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.Approve(moderatorID, approveReason); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	moderatorID, err := domain.NewModeratorID(params.ModeratorID)
	if err != nil {
		return mapDomainError(err)
	}

	history, err := s.repository.History(ctx, productID, "product_rejected", "", "")
	if err != nil {
		return mapDomainError(err)
	}

	isSecondRejection := len(history) > 0

	var rejectionReason domain.RejectionReason
	if params.Reason == "" {
		rejectionReason = domain.NewModeratorRejectionReason()
	} else if isSecondRejection {
		reason, err := domain.NewSecondRejectionReason(params.Reason)
		if err != nil {
			return mapDomainError(err)
		}
		rejectionReason = reason
	} else {
		reason, err := domain.NewRejectionReason(params.Reason)
		if err != nil {
			return mapDomainError(err)
		}
		rejectionReason = reason
	}

	product := domain.NewProduct(productID)
	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.Reject(moderatorID, rejectionReason); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	product := domain.NewProduct(productID)
	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.Delete(params.Reason); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	product := domain.NewProduct(productID)
	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.Restore(); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	moderatorID, err := domain.NewModeratorID(params.ModeratorID)
	if err != nil {
		return mapDomainError(err)
	}

	product := domain.NewProduct(productID)
	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.Block(moderatorID, params.Reason); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	product := domain.NewProduct(productID)
	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.Unblock(); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.Product{}, mapDomainError(err)
	}

	product := domain.NewProduct(productID)
	if err := s.repository.Load(ctx, product); err != nil {
		return contract.Product{}, mapDomainError(err)
	}

	result := toContractProduct(product)
	if params.IncludeTimestamps {
		result.CreatedAt = product.CreatedAt()
		result.UpdatedAt = product.UpdatedAt()
	}

	return result, nil
}

func toContractProduct(product *domain.Product) contract.Product {
	return contract.Product{
		ID:                product.ID().String(),
		Name:              product.Name().Value(),
		UserID:            product.UserID().String(),
		Status:            contract.ProductStatus(product.Status().String()),
		ApproveReason:     contract.ProductApproveReason(product.ApproveReason().Value()),
		RejectionReason:   contract.ProductRejectionReason(product.RejectionReason().Value()),
		Category:          product.Category().Value(),
		Price:             product.Price().Value(),
		Quantity:          product.Quantity().Value(),
		LowStockThreshold: product.LowStockThreshold().Value(),
		Description:       product.Description().Value(),
	}
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
	return s.listByStatus(ctx, domain.StatusPending, params.Page, params.Limit)
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
	return s.listByStatus(ctx, domain.StatusRejected, params.Page, params.Limit)
}

func (s *Service) listByStatus(ctx context.Context, status domain.ProductStatus, page, limit uint64) ([]contract.Product, error) {
	products, err := s.repository.ListByStatus(ctx, status, page, limit)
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
	products, err := s.repository.List(ctx, domain.ListFilter{
		Status:      domain.ProductStatus(params.Status),
		Category:    params.Category,
		PriceFrom:   params.PriceFrom,
		PriceTo:     params.PriceTo,
		SortBy:      params.SortBy,
		SortOrder:   params.SortOrder,
		CreatedFrom: params.CreatedFrom,
		CreatedTo:   params.CreatedTo,
	})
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
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return nil, mapDomainError(err)
	}

	history, err := s.repository.History(ctx, productID, string(params.EventType), params.DateFrom, params.DateTo)
	if err != nil {
		return nil, mapDomainError(err)
	}

	result := make([]contract.ProductHistoryRow, 0, len(history))
	for _, row := range history {
		result = append(result, contract.ProductHistoryRow{
			ID:              row.ID,
			Event:           contract.ProductEvent(row.Event),
			Name:            row.Name,
			ApproveReason:   contract.ProductApproveReason(row.ApproveReason),
			RejectionReason: contract.ProductRejectionReason(row.RejectionReason),
			ModeratorID:     row.ModeratorID,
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
		PeriodStart:   stats.PeriodStart,
		PeriodEnd:     stats.PeriodEnd,
		TotalCreated:  stats.TotalCreated,
		TotalApproved: stats.TotalApproved,
		TotalRejected: stats.TotalRejected,
	}

	for _, mod := range stats.ByModerator {
		result.ByModerator = append(result.ByModerator, contract.ModeratorStat{
			ModeratorID:    mod.ModeratorID,
			TotalApproved:  mod.TotalApproved,
			TotalRejected:  mod.TotalRejected,
			AvgTimeSeconds: mod.AvgTimeSeconds,
		})
	}

	return result, nil
}
