package products

import (
	"context"
	"strings"

	"architecture-bricks/app/products/domain"
	"architecture-bricks/contract"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
	repo   domain.Repository
	mapper *Mapper
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
	repo, err := NewRepository(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	return &Service{
		repo:   repo,
		mapper: NewMapper(),
	}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	name := normalizeName(params.Name)

	err = product.Create(params.UserID, name, params.Category, params.Description, params.Price, params.Quantity, params.RequirePriceQuantity, params.IdempotencyKey)
	if err != nil {
		return s.mapper.Map(err)
	}

	if name == autoApproveCatName || name == autoApproveDogName {
		if params.Price <= maxAutoApprovePrice {
			if err := product.AutoApprove(string(contract.ProductApproveReasonAuto)); err != nil {
				return s.mapper.Map(err)
			}
		}
	}

	err = s.repo.Save(ctx, product)
	if err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

const (
	autoApproveCatName = "Кот"
	autoApproveDogName = "Собака"
)

// maxAutoApprovePrice — максимальная цена для автоодобрения.
const maxAutoApprovePrice = 5000

// normalizeName удаляет лишние пробелы в названии: обрезает по краям и
// схлопывает внутренние множественные пробелы в один.
func normalizeName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = s.repo.Load(ctx, product)
	if err != nil {
		return s.mapper.Map(err)
	}

	name := normalizeName(params.Name)
	hasOtherChanges := params.NewCategory != nil || params.NewPrice != nil ||
		params.NewQuantity != nil || params.NewDescription != nil
	if name != "" && name == product.Name() && !hasOtherChanges {
		return s.mapper.Map(domain.ErrProductNameNotChanged)
	}

	err = product.Update(name, params.NewCategory, params.NewPrice, params.NewQuantity, params.NewDescription)
	if err != nil {
		return s.mapper.Map(err)
	}

	return s.mapper.Map(s.repo.Save(ctx, product))
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = s.repo.Load(ctx, product)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = product.UpdatePrice(params.Price)
	if err != nil {
		return s.mapper.Map(err)
	}

	return s.mapper.Map(s.repo.Save(ctx, product))
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = s.repo.Load(ctx, product)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = product.UpdateQuantity(params.Quantity)
	if err != nil {
		return s.mapper.Map(err)
	}

	return s.mapper.Map(s.repo.Save(ctx, product))
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = s.repo.Load(ctx, product)
	if err != nil {
		return s.mapper.Map(err)
	}

	reason := params.Reason
	if reason == "" {
		reason = string(contract.ProductApproveReasonModerator)
	}

	err = product.Approve(params.ModeratorID, reason)
	if err != nil {
		return s.mapper.Map(err)
	}

	return s.mapper.Map(s.repo.Save(ctx, product))
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = s.repo.Load(ctx, product)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = product.Reject(params.ModeratorID, params.Reason)
	if err != nil {
		return s.mapper.Map(err)
	}

	return s.mapper.Map(s.repo.Save(ctx, product))
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = s.repo.Load(ctx, product)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = product.Delete(params.Reason)
	if err != nil {
		return s.mapper.Map(err)
	}

	return s.mapper.Map(s.repo.Save(ctx, product))
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = s.repo.Load(ctx, product)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = product.RestoreDeleted()
	if err != nil {
		return s.mapper.Map(err)
	}

	return s.mapper.Map(s.repo.Save(ctx, product))
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = s.repo.Load(ctx, product)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = product.Block(params.ModeratorID, params.Reason)
	if err != nil {
		return s.mapper.Map(err)
	}

	return s.mapper.Map(s.repo.Save(ctx, product))
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = s.repo.Load(ctx, product)
	if err != nil {
		return s.mapper.Map(err)
	}

	err = product.Unblock(params.ModeratorID)
	if err != nil {
		return s.mapper.Map(err)
	}

	return s.mapper.Map(s.repo.Save(ctx, product))
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
	product, err := domain.NewProduct(params.ProductID)
	if err != nil {
		return contract.Product{}, s.mapper.Map(err)
	}

	err = s.repo.Load(ctx, product)
	if err != nil {
		return contract.Product{}, s.mapper.Map(err)
	}

	result := contract.Product{
		ID:              product.ID(),
		Name:            product.Name(),
		UserID:          product.UserID(),
		Category:        product.Category(),
		Description:     product.Description(),
		Price:           product.Price(),
		Quantity:        product.Quantity(),
		Status:          contract.ProductStatus(product.Status()),
		ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
		RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
	}

	if params.IncludeTimestamps {
		result.CreatedAt = product.CreatedAt()
		result.UpdatedAt = product.UpdatedAt()
	}

	return result, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
	products, err := s.repo.Pending(ctx, params.Page, params.Limit)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	return s.toContractProducts(products), nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
	products, err := s.repo.Rejected(ctx, params.Page, params.Limit)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	return s.toContractProducts(products), nil
}

func (s *Service) toContractProducts(products []domain.Product) []contract.Product {
	rows := make([]contract.Product, 0, len(products))
	for i := range products {
		p := &products[i]
		rows = append(rows, contract.Product{
			ID:              p.ID(),
			Name:            p.Name(),
			UserID:          p.UserID(),
			Category:        p.Category(),
			Description:     p.Description(),
			Price:           p.Price(),
			Quantity:        p.Quantity(),
			Status:          contract.ProductStatus(p.Status()),
			ApproveReason:   contract.ProductApproveReason(p.ApproveReason()),
			RejectionReason: contract.ProductRejectionReason(p.RejectionReason()),
		})
	}

	return rows
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
	products, err := s.repo.List(ctx, string(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	return s.toContractProducts(products), nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
	products, err := s.repo.Search(ctx, params.Query, params.SearchIn)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	return s.toContractProducts(products), nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
	if _, err := domain.NewProduct(params.ProductID); err != nil {
		return nil, s.mapper.Map(err)
	}

	items, err := s.repo.History(ctx, params.ProductID, string(params.EventType), params.DateFrom, params.DateTo)
	if err != nil {
		return nil, s.mapper.Map(err)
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
			Reason:          item.Reason,
		})
	}

	return rows, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
	stats, err := s.repo.Statistics(ctx, params.DateFrom, params.DateTo)
	if err != nil {
		return contract.ModerationStats{}, s.mapper.Map(err)
	}

	byModerator := make([]contract.ModeratorStat, 0, len(stats.ByModerator))
	for _, m := range stats.ByModerator {
		byModerator = append(byModerator, contract.ModeratorStat{
			ModeratorID:    m.ModeratorID,
			TotalApproved:  m.TotalApproved,
			TotalRejected:  m.TotalRejected,
			AvgTimeSeconds: m.AvgTimeSeconds,
		})
	}

	return contract.ModerationStats{
		PeriodStart:   params.DateFrom,
		PeriodEnd:     params.DateTo,
		TotalCreated:  stats.TotalCreated,
		TotalApproved: stats.TotalApproved,
		TotalRejected: stats.TotalRejected,
		ByModerator:   byModerator,
	}, nil
}
