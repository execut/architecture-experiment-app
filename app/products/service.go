package products

import (
	"context"
	"errors"
	"unicode/utf8"

	"architecture-bricks/app/products/domain"
	"architecture-bricks/contract"
)

const secondRejectReasonMinLength = 50

var _ contract.Application = (*Service)(nil)

type Service struct {
	repo domain.Repository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
	repo, err := NewRepository(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	return &Service{repo: repo}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.ErrInvalidProductID
	}

	user, err := domain.NewUser(params.UserID)
	if err != nil {
		return contract.ErrInvalidUserID
	}

	product := domain.NewProduct(productID)

	category := domain.NewProductCategory(params.Category)
	price, err := domain.NewProductPrice(params.Price)
	if err != nil {
		if errors.Is(err, domain.ErrProductPriceExceeded) {
			return contract.ErrProductPriceExceeded
		}

		return err
	}
	quantity := domain.NewProductQuantity(params.Quantity)
	description := domain.NewProductDescription(params.Description)

	if params.RequirePriceQuantity {
		if params.Price == 0 {
			return contract.ErrProductPriceRequired
		}

		if params.Quantity == 0 {
			return contract.ErrProductQuantityRequired
		}
	}

	if params.IdempotencyKey != "" {
		exists, err := s.repo.ExistsByIdempotencyKey(ctx, params.IdempotencyKey)
		if err != nil {
			return err
		}

		if exists {
			return nil
		}
	}

	if err = product.Create(params.Name, user, category, price, quantity, description); err != nil {
		if errors.Is(err, domain.ErrProductNameRequired) {
			return contract.ErrProductNameRequired
		}

		if errors.Is(err, domain.ErrProductNameTooLong) {
			return contract.ErrProductNameTooLong
		}

		if errors.Is(err, domain.ErrProductNameInvalidChars) {
			return contract.ErrProductNameInvalidChars
		}

		return err
	}

	product.SetIdempotencyKey(params.IdempotencyKey)

	err = s.repo.Save(ctx, product)
	if errors.Is(err, domain.ErrProductAlreadyExists) {
		return contract.ErrProductAlreadyExists
	}

	return err
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.ErrInvalidProductID
	}

	user, err := domain.NewUser(params.UserID)
	if err != nil {
		return contract.ErrInvalidUserID
	}

	product := domain.NewProduct(productID)

	if err = s.repo.Load(ctx, product); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return contract.ErrProductNotFound
		}

		return err
	}

	if err = product.Rename(params.Name, user); err != nil {
		if errors.Is(err, domain.ErrProductNameNotChanged) {
			if params.NewCategory == nil && params.NewPrice == nil && params.NewQuantity == nil && params.NewDescription == nil {
				return contract.ErrProductNameNotChanged
			}
		} else {
			if errors.Is(err, domain.ErrProductNameRequired) {
				return contract.ErrProductNameRequired
			}

			if errors.Is(err, domain.ErrProductNameTooLong) {
				return contract.ErrProductNameTooLong
			}

			if errors.Is(err, domain.ErrProductNameInvalidChars) {
				return contract.ErrProductNameInvalidChars
			}

			return err
		}
	}

	if params.NewCategory != nil {
		product.UpdateCategory(domain.NewProductCategory(*params.NewCategory))
	}
	if params.NewPrice != nil {
		price, err := domain.NewProductPrice(*params.NewPrice)
		if err != nil {
			if errors.Is(err, domain.ErrProductPriceExceeded) {
				return contract.ErrProductPriceExceeded
			}

			return err
		}

		product.UpdatePrice(price)
	}
	if params.NewQuantity != nil {
		product.UpdateQuantity(domain.NewProductQuantity(*params.NewQuantity))
	}
	if params.NewDescription != nil {
		product.UpdateDescription(domain.NewProductDescription(*params.NewDescription))
	}

	err = s.repo.Save(ctx, product)
	if errors.Is(err, domain.ErrProductAlreadyChanged) {
		return contract.ErrProductAlreadyChanged
	}

	return err
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := domain.NewUser(params.UserID); err != nil {
		return contract.ErrInvalidUserID
	}

	product := domain.NewProduct(productID)

	if err = s.repo.Load(ctx, product); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return contract.ErrProductNotFound
		}

		return err
	}

	price, err := domain.NewProductPrice(params.Price)
	if err != nil {
		if errors.Is(err, domain.ErrProductPriceExceeded) {
			return contract.ErrProductPriceExceeded
		}

		return err
	}

	product.UpdatePrice(price)

	err = s.repo.Save(ctx, product)
	if errors.Is(err, domain.ErrProductAlreadyChanged) {
		return contract.ErrProductAlreadyChanged
	}

	return err
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := domain.NewUser(params.UserID); err != nil {
		return contract.ErrInvalidUserID
	}

	product := domain.NewProduct(productID)

	if err = s.repo.Load(ctx, product); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return contract.ErrProductNotFound
		}

		return err
	}

	product.UpdateQuantity(domain.NewProductQuantity(params.Quantity))

	err = s.repo.Save(ctx, product)
	if errors.Is(err, domain.ErrProductAlreadyChanged) {
		return contract.ErrProductAlreadyChanged
	}

	return err
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.ErrInvalidProductID
	}

	moderator, err := domain.NewModerator(params.ModeratorID)
	if err != nil {
		return contract.ErrInvalidUserID
	}

	product := domain.NewProduct(productID)

	if err = s.repo.Load(ctx, product); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return contract.ErrProductNotFound
		}

		return err
	}

	if err = product.Approve(moderator, params.Reason); err != nil {
		if errors.Is(err, domain.ErrProductAlreadyApproved) {
			return contract.ErrProductAlreadyApproved
		}

		if errors.Is(err, domain.ErrSelfModeration) {
			return contract.ErrSelfModeration
		}

		if errors.Is(err, domain.ErrProductCannotBeApproved) {
			return contract.ErrProductCannotBeApproved
		}

		return err
	}

	err = s.repo.Save(ctx, product)
	if errors.Is(err, domain.ErrProductAlreadyChanged) {
		return contract.ErrProductAlreadyChanged
	}

	return err
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.ErrInvalidProductID
	}

	moderator, err := domain.NewModerator(params.ModeratorID)
	if err != nil {
		return contract.ErrInvalidUserID
	}

	product := domain.NewProduct(productID)

	if err = s.repo.Load(ctx, product); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return contract.ErrProductNotFound
		}

		return err
	}

	if params.Reason != "" {
		history, err := s.repo.GetHistory(ctx, productID.Value(), string(contract.EventProductRejected), "", "")
		if err != nil {
			return err
		}

		if len(history) > 0 && utf8.RuneCountInString(params.Reason) < secondRejectReasonMinLength {
			return contract.ErrSecondRejectReasonTooShort
		}
	}

	if err = product.Reject(moderator, params.Reason); err != nil {
		if errors.Is(err, domain.ErrProductAlreadyRejected) {
			return contract.ErrProductAlreadyRejected
		}

		if errors.Is(err, domain.ErrRejectReasonRequired) {
			return contract.ErrRejectReasonRequired
		}

		if errors.Is(err, domain.ErrRejectReasonTooShort) {
			return contract.ErrRejectReasonTooShort
		}

		return err
	}

	err = s.repo.Save(ctx, product)
	if errors.Is(err, domain.ErrProductAlreadyChanged) {
		return contract.ErrProductAlreadyChanged
	}

	return err
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.ErrInvalidProductID
	}

	product := domain.NewProduct(productID)

	if err = s.repo.Load(ctx, product); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return contract.ErrProductNotFound
		}

		return err
	}

	if err = product.Delete(params.Reason); err != nil {
		if errors.Is(err, domain.ErrProductAlreadyDeleted) {
			return contract.ErrProductAlreadyDeleted
		}

		return err
	}

	err = s.repo.Save(ctx, product)
	if errors.Is(err, domain.ErrProductAlreadyChanged) {
		return contract.ErrProductAlreadyChanged
	}

	return err
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.ErrInvalidProductID
	}

	product := domain.NewProduct(productID)

	if err = s.repo.Load(ctx, product); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return contract.ErrProductNotFound
		}

		return err
	}

	product.Restore()

	err = s.repo.Save(ctx, product)
	if errors.Is(err, domain.ErrProductAlreadyChanged) {
		return contract.ErrProductAlreadyChanged
	}

	return err
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.ErrInvalidProductID
	}

	moderator, err := domain.NewModerator(params.ModeratorID)
	if err != nil {
		return contract.ErrInvalidUserID
	}

	product := domain.NewProduct(productID)

	if err = s.repo.Load(ctx, product); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return contract.ErrProductNotFound
		}

		return err
	}

	if err = product.Block(moderator, params.Reason); err != nil {
		return err
	}

	err = s.repo.Save(ctx, product)
	if errors.Is(err, domain.ErrProductAlreadyChanged) {
		return contract.ErrProductAlreadyChanged
	}

	return err
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.ErrInvalidProductID
	}

	moderator, err := domain.NewModerator(params.ModeratorID)
	if err != nil {
		return contract.ErrInvalidUserID
	}

	product := domain.NewProduct(productID)

	if err = s.repo.Load(ctx, product); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return contract.ErrProductNotFound
		}

		return err
	}

	product.Unblock(moderator)

	err = s.repo.Save(ctx, product)
	if errors.Is(err, domain.ErrProductAlreadyChanged) {
		return contract.ErrProductAlreadyChanged
	}

	return err
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return contract.Product{}, contract.ErrInvalidProductID
	}

	product := domain.NewProduct(productID)

	if err = s.repo.Load(ctx, product); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return contract.Product{}, contract.ErrProductNotFound
		}

		return contract.Product{}, err
	}

	result := contract.Product{
		ID:              product.ID(),
		Name:            product.Name(),
		UserID:          product.UserID(),
		Status:          contract.ProductStatus(product.Status()),
		ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
		RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
		Category:        product.Category(),
		Price:           product.Price(),
		Quantity:        product.Quantity(),
		Description:     product.Description(),
	}

	if params.IncludeTimestamps {
		result.CreatedAt = product.CreatedAt()
		result.UpdatedAt = product.UpdatedAt()
	}

	return result, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
	products, err := s.repo.ListPending(ctx, params.Page, params.Limit)
	if err != nil {
		return nil, err
	}

	result := make([]contract.Product, len(products))
	for i, p := range products {
		result[i] = contract.Product{
			ID:     p.ID(),
			Name:   p.Name(),
			UserID: p.UserID(),
			Status: contract.ProductStatus(p.Status()),
		}
	}

	return result, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
	products, err := s.repo.ListRejected(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]contract.Product, len(products))
	for i, p := range products {
		result[i] = contract.Product{
			ID:              p.ID(),
			Name:            p.Name(),
			UserID:          p.UserID(),
			Status:          contract.ProductStatus(p.Status()),
			RejectionReason: contract.ProductRejectionReason(p.RejectionReason()),
		}
	}

	return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
	products, err := s.repo.ListFiltered(ctx, domain.ProductStatus(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
	if err != nil {
		return nil, err
	}

	result := make([]contract.Product, len(products))
	for i, p := range products {
		result[i] = contract.Product{
			ID:              p.ID(),
			Name:            p.Name(),
			UserID:          p.UserID(),
			Status:          contract.ProductStatus(p.Status()),
			ApproveReason:   contract.ProductApproveReason(p.ApproveReason()),
			RejectionReason: contract.ProductRejectionReason(p.RejectionReason()),
			Category:        p.Category(),
			Price:           p.Price(),
			Quantity:        p.Quantity(),
		}
	}

	return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
	products, err := s.repo.ListSearch(ctx, params.Query, params.SearchIn)
	if err != nil {
		return nil, err
	}

	result := make([]contract.Product, len(products))
	for i, p := range products {
		result[i] = contract.Product{
			ID:     p.ID(),
			Name:   p.Name(),
			UserID: p.UserID(),
			Status: contract.ProductStatus(p.Status()),
		}
	}

	return result, nil
}

func (s *Service) ProductHistory(
	ctx context.Context,
	params contract.ProductHistory,
) ([]contract.ProductHistoryRow, error) {
	productID, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return nil, contract.ErrInvalidProductID
	}

	history, err := s.repo.GetHistory(ctx, productID.Value(), string(params.EventType), params.DateFrom, params.DateTo)
	if err != nil {
		return nil, err
	}

	result := make([]contract.ProductHistoryRow, len(history))
	for i, row := range history {
		result[i] = contract.ProductHistoryRow{
			ID:              row.ID,
			Event:           contract.ProductEvent(row.Event),
			Name:            row.Name,
			ModeratorID:     row.ModeratorID,
			ApproveReason:   contract.ProductApproveReason(row.ApproveReason),
			RejectionReason: contract.ProductRejectionReason(row.RejectionReason),
			Price:           row.Price,
			Quantity:        row.Quantity,
			Reason:          row.Reason,
		}
	}

	return result, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
	stats, err := s.repo.ModerationStatistics(ctx, params.DateFrom, params.DateTo)
	if err != nil {
		return contract.ModerationStats{}, err
	}

	result := contract.ModerationStats{
		PeriodStart:   params.DateFrom,
		PeriodEnd:     params.DateTo,
		TotalCreated:  stats.TotalCreated,
		TotalApproved: stats.TotalApproved,
		TotalRejected: stats.TotalRejected,
	}

	result.ByModerator = make([]contract.ModeratorStat, len(stats.ByModerator))
	for i, m := range stats.ByModerator {
		result.ByModerator[i] = contract.ModeratorStat{
			ModeratorID:   m.ModeratorID,
			TotalApproved: m.TotalApproved,
			TotalRejected: m.TotalRejected,
		}
	}

	return result, nil
}
