package products

import (
    "context"
    "errors"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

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
        repository: &postgresRepository{pool: pool},
    }, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    product, err := domain.NewProduct(params.ProductID)
    if err != nil {
        return mapDomainError(err)
    }

	if err := product.Create(params.Name, params.UserID, params.Category, params.Price, params.Quantity, params.LowStockThreshold, params.Description, params.IdempotencyKey, params.RequirePriceQuantity); err != nil {
		return mapDomainError(err)
	}

	if err := product.AutoApprove(); err != nil {
		return mapDomainError(err)
	}

	if err := product.AutoReject(); err != nil {
		return mapDomainError(err)
	}

	if params.IdempotencyKey != "" {
		exists, err := s.repository.ExistsByKey(ctx, params.IdempotencyKey)
		if err != nil {
			return err
		}
		if exists {
			return nil
		}
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	nameChanged := false
	if params.Name != product.Name() {
		if err := product.UpdateName(params.Name); err != nil {
			return mapDomainError(err)
		}
		nameChanged = true
	}

	hasOtherChanges := false
	if params.NewCategory != nil {
		if err := product.UpdateCategory(*params.NewCategory); err != nil {
			return mapDomainError(err)
		}
		hasOtherChanges = true
	}
	if params.NewPrice != nil {
		if err := product.UpdatePrice(*params.NewPrice); err != nil {
			return mapDomainError(err)
		}
		hasOtherChanges = true
	}
	if params.NewQuantity != nil {
		if err := product.UpdateQuantity(*params.NewQuantity); err != nil {
			return mapDomainError(err)
		}
		hasOtherChanges = true
	}
	if params.NewDescription != nil {
		if err := product.UpdateDescription(*params.NewDescription); err != nil {
			return mapDomainError(err)
		}
		hasOtherChanges = true

		if err := product.AutoReject(); err != nil {
			return mapDomainError(err)
		}
	}

	if !nameChanged && !hasOtherChanges {
		return mapDomainError(domain.ErrProductNameNotChanged)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.UpdatePrice(params.Price); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.UpdateQuantity(params.Quantity); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.Approve(params.ModeratorID, params.Reason); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.Reject(params.ModeratorID, params.Reason); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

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
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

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
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Load(ctx, product); err != nil {
		return mapDomainError(err)
	}

	if err := product.Block(params.Reason); err != nil {
		return mapDomainError(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return mapDomainError(err)
	}

	return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return mapDomainError(err)
	}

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
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return contract.Product{}, mapDomainError(err)
	}

	if err := s.repository.Load(ctx, product); err != nil {
		return contract.Product{}, mapDomainError(err)
	}

	if params.IncludeTimestamps {
		createdAt, updatedAt, err := s.repository.LoadTimestamps(ctx, params.ProductID)
		if err != nil {
			return contract.Product{}, err
		}
		product.SetTimestamps(createdAt, updatedAt)
	}

	return toContractProduct(product), nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
	products, err := s.repository.Pending(ctx, params.Page, params.Limit)
	if err != nil {
		return nil, err
	}

	result := make([]contract.Product, 0, len(products))
	for i := range products {
		result = append(result, toContractProduct(&products[i]))
	}

	return result, nil
}

func toContractProduct(product *domain.Product) contract.Product {
	return contract.Product{
		ID:              product.ID(),
		Name:            product.Name(),
		UserID:          product.UserID(),
		Status:          contract.ProductStatus(product.Status()),
		ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
		RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
		Category:        product.Category(),
		Price:           product.Price(),
		Quantity:        product.Quantity(),
		LowStockThreshold: product.LowStockThreshold(),
		Description:     product.Description(),
		CreatedAt:       product.CreatedAt(),
		UpdatedAt:       product.UpdatedAt(),
	}
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
	products, err := s.repository.Rejected(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]contract.Product, 0, len(products))
	for i := range products {
		result = append(result, toContractProduct(&products[i]))
	}

	return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
	products, err := s.repository.List(ctx, domain.ProductStatus(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
	if err != nil {
		return nil, err
	}

	result := make([]contract.Product, 0, len(products))
	for i := range products {
		result = append(result, toContractProduct(&products[i]))
	}

	return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
	products, err := s.repository.Search(ctx, params.Query, params.SearchIn)
	if err != nil {
		return nil, err
	}

	result := make([]contract.Product, 0, len(products))
	for i := range products {
		result = append(result, toContractProduct(&products[i]))
	}

	return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
	if _, err := domain.NewProduct(params.ProductID); err != nil {
		return nil, mapDomainError(err)
	}

	items, err := s.repository.LoadHistory(ctx, params.ProductID, string(params.EventType), params.DateFrom, params.DateTo)
	if err != nil {
		return nil, err
	}

	rows := make([]contract.ProductHistoryRow, 0, len(items))
	for _, item := range items {
		rows = append(rows, contract.ProductHistoryRow{
			ID:              item.ID,
			Event:           contract.ProductEvent(item.Event),
			ModeratorID:     item.ModeratorID,
			Name:            item.Name,
			ApproveReason:   contract.ProductApproveReason(item.ApproveReason),
			RejectionReason: contract.ProductRejectionReason(item.RejectionReason),
			Price:           item.Price,
			Quantity:        item.Quantity,
			Category:        item.Category,
			Reason:          item.Reason,
		})
	}

	return rows, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
	stats, err := s.repository.Statistics(ctx, params.DateFrom, params.DateTo)
	if err != nil {
		return contract.ModerationStats{}, err
	}

	return contract.ModerationStats{
		PeriodStart:   params.DateFrom,
		PeriodEnd:     params.DateTo,
		TotalCreated:  stats.TotalCreated,
		TotalApproved: stats.TotalApproved,
		TotalRejected: stats.TotalRejected,
		ByModerator:   toContractModeratorStats(stats.ByModerator),
	}, nil
}

func toContractModeratorStats(stats []domain.ModeratorStat) []contract.ModeratorStat {
	result := make([]contract.ModeratorStat, 0, len(stats))
	for _, s := range stats {
		result = append(result, contract.ModeratorStat{
			ModeratorID:    s.ModeratorID,
			TotalApproved:  s.TotalApproved,
			TotalRejected:  s.TotalRejected,
			AvgTimeSeconds: s.AvgTimeSeconds,
		})
	}
	return result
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
    case errors.Is(err, domain.ErrProductNotDeleted):
        return contract.ErrProductNotDeleted
    case errors.Is(err, domain.ErrProductBlocked):
        return contract.ErrProductBlocked
    case errors.Is(err, domain.ErrProductCannotBeApproved):
        return contract.ErrProductCannotBeApproved
    default:
        return err
    }
}
