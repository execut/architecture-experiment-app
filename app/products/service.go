package products

import (
	"context"

	"architecture-bricks/app/products/domain"
	"architecture-bricks/contract"
	businessevents "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"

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

	if params.RequirePriceQuantity {
		if err := domain.ValidateRequiredPriceQuantity(domain.NewPrice(params.Price), domain.NewQuantity(params.Quantity)); err != nil {
			return s.mapper.Map(err)
		}
	}

	product := domain.NewProduct(productID)
	product.Create(name, userID, domain.Category(params.Category), domain.NewPrice(params.Price), domain.NewQuantity(params.Quantity), domain.Description(params.Description))

	if domain.IsAutoApprovable(name, domain.NewPrice(params.Price)) {
		product.ApproveAuto()
	}

	if domain.IsAutoRejectable(domain.Description(params.Description)) {
		product.AutoReject()
	}

	if err := s.repository.Create(ctx, product, params.IdempotencyKey); err != nil {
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

	var newCategory *domain.Category
	if params.NewCategory != nil {
		c := domain.Category(*params.NewCategory)
		newCategory = &c
	}
	var newPrice *domain.Price
	if params.NewPrice != nil {
		p := domain.NewPrice(*params.NewPrice)
		newPrice = &p
	}
	var newQuantity *domain.Quantity
	if params.NewQuantity != nil {
		q := domain.NewQuantity(*params.NewQuantity)
		newQuantity = &q
	}
	var newDescription *domain.Description
	if params.NewDescription != nil {
		d := domain.Description(*params.NewDescription)
		newDescription = &d
	}

	if err := product.Update(name, newCategory, newPrice, newQuantity, newDescription); err != nil {
		return s.mapper.Map(err)
	}

	if newDescription != nil && domain.IsAutoRejectable(*newDescription) {
		product.AutoReject()
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
	id, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	product, err := s.repository.Load(ctx, id)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := domain.ValidatePrice(domain.NewPrice(params.Price)); err != nil {
		return s.mapper.Map(err)
	}

	product.UpdatePrice(domain.NewPrice(params.Price))

	if err := s.repository.Save(ctx, product); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
	id, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	product, err := s.repository.Load(ctx, id)
	if err != nil {
		return s.mapper.Map(err)
	}

	product.UpdateQuantity(domain.NewQuantity(params.Quantity))

	if err := s.repository.Save(ctx, product); err != nil {
		return s.mapper.Map(err)
	}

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

	reason := params.Reason
	if reason == "" {
		reason = domain.ApproveReasonModerator.String()
	}

	if err := product.Approve(moderatorID, domain.ApproveReason(reason)); err != nil {
		return s.mapper.Map(err)
	}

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

	reason := params.Reason
	if reason == "" {
		reason = domain.RejectionReasonModerator.String()
	}

	if err := product.Reject(moderatorID, domain.RejectionReason(reason)); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
	id, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	product, err := s.repository.Load(ctx, id)
	if err != nil {
		return s.mapper.Map(err)
	}

	if err := product.Delete(params.Reason); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
	id, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return s.mapper.Map(err)
	}

	product, err := s.repository.Load(ctx, id)
	if err != nil {
		return s.mapper.Map(err)
	}

	product.Restore()

	if err := s.repository.Save(ctx, product); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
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

	if err := product.Block(moderatorID, params.Reason); err != nil {
		return s.mapper.Map(err)
	}

	if err := s.repository.Save(ctx, product); err != nil {
		return s.mapper.Map(err)
	}

	return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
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

	product.Unblock(moderatorID)

	if err := s.repository.Save(ctx, product); err != nil {
		return s.mapper.Map(err)
	}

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

	result := mapProduct(product)

	if params.IncludeTimestamps {
		createdAt, updatedAt, err := s.repository.Timestamps(ctx, id)
		if err != nil {
			return contract.Product{}, s.mapper.Map(err)
		}
		result.CreatedAt = createdAt
		result.UpdatedAt = updatedAt
	}

	return result, nil
}

func mapProduct(product *domain.Product) contract.Product {
	return contract.Product{
		ID:              product.ID().String(),
		Name:            product.Name().String(),
		UserID:          product.UserID().String(),
		Status:          contract.ProductStatus(product.Status()),
		ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
		RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
		Category:        product.Category().String(),
		Price:           product.Price().Value(),
		Quantity:        product.Quantity().Value(),
		Description:     product.Description().String(),
	}
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
	products, err := s.repository.Pending(ctx, params.Page, params.Limit)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, mapProduct(product))
	}

	return result, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
	products, err := s.repository.Rejected(ctx)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, mapProduct(product))
	}

	return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
	products, err := s.repository.List(ctx, domain.Status(params.Status), domain.Category(params.Category), params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, mapProduct(product))
	}

	return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
	products, err := s.repository.Search(ctx, params.Query, params.SearchIn)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	result := make([]contract.Product, 0, len(products))
	for _, product := range products {
		result = append(result, mapProduct(product))
	}

	return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
	id, err := domain.NewProductID(params.ProductID)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	events, err := s.repository.Events(ctx, id, params.DateFrom, params.DateTo)
	if err != nil {
		return nil, s.mapper.Map(err)
	}

	rows := make([]contract.ProductHistoryRow, 0, len(events))
	for _, record := range events {
		row := mapHistoryRow(record.Event)
		if params.EventType != "" && row.Event != params.EventType {
			continue
		}
		if hasHistoryID(record.Event.Payload()) {
			row.ID = record.ID
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func mapHistoryRow(event businessevents.Event) contract.ProductHistoryRow {
	row := contract.ProductHistoryRow{}

	switch payload := event.Payload().(type) {
	case domain.EventProductCreated:
		row.Event = contract.EventProductCreated
		row.Name = payload.Name.String()
	case domain.EventProductUpdated:
		row.Event = contract.EventProductUpdated
		row.Name = payload.Name.String()
	case domain.EventProductApproved:
		row.Event = contract.EventProductApproved
		row.ModeratorID = payload.ModeratorID.String()
		row.Name = payload.Name.String()
		row.ApproveReason = contract.ProductApproveReason(payload.Reason)
	case domain.EventProductRejected:
		row.Event = contract.EventProductRejected
		row.ModeratorID = payload.ModeratorID.String()
		row.Name = payload.Name.String()
		row.RejectionReason = contract.ProductRejectionReason(payload.Reason)
	case domain.EventProductAutoApproved:
		row.Event = contract.EventProductAutoApproved
		row.Name = payload.Name.String()
		row.ApproveReason = contract.ProductApproveReason(payload.Reason)
	case domain.EventProductDeleted:
		row.Event = contract.EventProductDeleted
		row.Name = payload.Name.String()
		row.Reason = payload.Reason
	case domain.EventProductRestored:
		row.Event = contract.EventProductRestored
		row.Name = payload.Name.String()
	case domain.EventProductPriceChanged:
		row.Event = contract.EventProductPriceChanged
		row.Price = payload.Price.Value()
	case domain.EventProductQuantityChanged:
		row.Event = contract.EventProductQuantityChanged
		row.Quantity = payload.Quantity.Value()
	case domain.EventProductBlocked:
		row.Event = contract.EventProductBlocked
		row.Name = payload.Name.String()
		row.ModeratorID = payload.ModeratorID.String()
		row.Reason = payload.Reason
	case domain.EventProductUnblocked:
		row.Event = contract.EventProductUnblocked
		row.Name = payload.Name.String()
		row.ModeratorID = payload.ModeratorID.String()
	}

	return row
}

// hasHistoryID возвращает true, если для события в истории должен заполняться идентификатор.
// Полевые изменения (цена, количество) не являются действиями модерации и не имеют идентификатора.
func hasHistoryID(payload interface{}) bool {
	switch payload.(type) {
	case domain.EventProductPriceChanged, domain.EventProductQuantityChanged:
		return false
	default:
		return true
	}
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
	created, approved, rejected, byModerator, err := s.repository.ModerationStats(ctx, params.DateFrom, params.DateTo)
	if err != nil {
		return contract.ModerationStats{}, s.mapper.Map(err)
	}

	result := contract.ModerationStats{
		PeriodStart:   params.DateFrom,
		PeriodEnd:     params.DateTo,
		TotalCreated:  created,
		TotalApproved: approved,
		TotalRejected: rejected,
	}

	for _, m := range byModerator {
		result.ByModerator = append(result.ByModerator, contract.ModeratorStat{
			ModeratorID:   m.ModeratorID,
			TotalApproved: m.TotalApproved,
			TotalRejected: m.TotalRejected,
		})
	}

	return result, nil
}
