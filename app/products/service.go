package products

import (
	"context"

	"architecture-bricks/app/products/domain"

	"architecture-bricks/contract"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
	productRepository domain.ProductRepository
	mapper            *Mapper
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	return &Service{
		productRepository: NewProductRepository(pool),
		mapper:            NewMapper(),
	}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
	product, err := domain.NewProduct(params.ProductID, params.UserID, params.Name, params.Category, params.Price, params.Quantity, params.LowStockThreshold, params.Description, params.RequirePriceQuantity, params.IdempotencyKey)
	if err != nil {
		return s.mapper.Map(err)
	}

	product.AutoApproveIfMatches()
	product.AutoRejectIfSuspicious()

	if err := s.productRepository.Create(ctx, product, product.EventList()); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
	product, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := product.ApplyUpdate(params.Name, params.NewCategory, params.NewPrice, params.NewQuantity, params.NewDescription); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.productRepository.Update(ctx, product, product.EventList()); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
	product, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := product.ChangePrice(params.Price); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.productRepository.Update(ctx, product, product.EventList()); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
	product, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := product.ChangeQuantity(params.Quantity); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.productRepository.Update(ctx, product, product.EventList()); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
	product, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := product.Approve(params.ModeratorID, params.Reason); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.productRepository.Update(ctx, product, product.EventList()); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
	product, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	isRepeat, err := s.hasRejection(ctx, params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := product.Reject(params.ModeratorID, params.Reason, isRepeat); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.productRepository.Update(ctx, product, product.EventList()); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) hasRejection(ctx context.Context, productID string) (bool, error) {
	events, err := s.productRepository.ListEvents(ctx, productID, "", "", "")
	if err != nil {
		return false, err
	}

	for _, event := range events {
		if event.Type == domain.EventProductRejected {
			return true, nil
		}
	}

	return false, nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
	product, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := product.MarkDeleted(params.Reason); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.productRepository.Update(ctx, product, product.EventList()); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
	product, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := product.Restore(); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.productRepository.Update(ctx, product, product.EventList()); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
	product, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := product.Block(params.ModeratorID, params.Reason); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.productRepository.Update(ctx, product, product.EventList()); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
	product, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := product.Unblock(params.ModeratorID); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.productRepository.Update(ctx, product, product.EventList()); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
	product, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return contract.Product{}, s.mapper.Map(err)
	}

	result := mapProduct(product)
	if params.IncludeTimestamps {
		result.CreatedAt = product.CreatedAt()
		result.UpdatedAt = product.UpdatedAt()
	}

	return result, nil
}

func mapProduct(product *domain.Product) contract.Product {
	return contract.Product{
		ID:                product.ID(),
		Name:              product.Name(),
		UserID:            product.UserID(),
		Category:          product.Category(),
		Description:       product.Description(),
		Price:             product.Price(),
		Quantity:          product.Quantity(),
		LowStockThreshold: product.LowStockThreshold(),
		Status:            contract.ProductStatus(product.Status()),
		ApproveReason:     contract.ProductApproveReason(product.ApproveReason()),
		RejectionReason:   contract.ProductRejectionReason(product.RejectionReason()),
	}
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
	return s.listByStatus(ctx, "pending", params.Page, params.Limit)
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
	return s.listByStatus(ctx, "rejected", params.Page, params.Limit)
}

func (s *Service) listByStatus(ctx context.Context, status string, page uint64, limit uint64) ([]contract.Product, error) {
	offset := uint64(0)
	if limit > 0 {
		if page < 1 {
			page = 1
		}

		offset = (page - 1) * limit
	}

	products, err := s.productRepository.ListByStatus(ctx, status, limit, offset)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	rows := make([]contract.Product, 0, len(products))
	for _, product := range products {
		rows = append(rows, mapProduct(product))
	}

	return rows, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
	products, err := s.productRepository.List(ctx, string(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	rows := make([]contract.Product, 0, len(products))
	for _, product := range products {
		rows = append(rows, mapProduct(product))
	}

	return rows, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
	products, err := s.productRepository.Search(ctx, params.Query, params.SearchIn)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	rows := make([]contract.Product, 0, len(products))
	for _, product := range products {
		rows = append(rows, mapProduct(product))
	}

	return rows, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return nil, s.mapper.Map(domain.ErrInvalidProductID)
	}

	events, err := s.productRepository.ListEvents(ctx, params.ProductID, string(params.EventType), params.DateFrom, params.DateTo)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	rows := make([]contract.ProductHistoryRow, 0, len(events))
	for _, event := range events {
		rows = append(rows, mapHistoryRow(event))
	}

	return rows, nil
}

func mapHistoryRow(event domain.Event) contract.ProductHistoryRow {
	return contract.ProductHistoryRow{
		ID:              event.ID,
		Event:           contract.ProductEvent(event.Type),
		ModeratorID:     event.ModeratorID,
		Name:            event.Name,
		ApproveReason:   contract.ProductApproveReason(event.ApproveReason),
		RejectionReason: contract.ProductRejectionReason(event.RejectionReason),
		Price:           event.Price,
		Quantity:        event.Quantity,
		Category:        event.Category,
		Reason:          event.Reason,
	}
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
	dateFrom, err := time.Parse("2006-01-02", params.DateFrom)
	if err != nil {
		return contract.ModerationStats{}, err
	}

	dateTo, err := time.Parse("2006-01-02", params.DateTo)
	if err != nil {
		return contract.ModerationStats{}, err
	}

	stats, err := s.productRepository.ModerationStats(ctx, dateFrom, dateTo)
	if err != nil {
		return contract.ModerationStats{}, s.mapper.Map(err)
	}

	result := contract.ModerationStats{
		PeriodStart:   params.DateFrom,
		PeriodEnd:     params.DateTo,
		TotalCreated:  stats.TotalCreated,
		TotalApproved: stats.TotalApproved,
		TotalRejected: stats.TotalRejected,
		ByModerator:   make([]contract.ModeratorStat, 0, len(stats.ByModerator)),
	}

	for _, ms := range stats.ByModerator {
		result.ByModerator = append(result.ByModerator, contract.ModeratorStat{
			ModeratorID:   ms.ModeratorID,
			TotalApproved: ms.TotalApproved,
			TotalRejected: ms.TotalRejected,
		})
	}

	return result, nil
}
