package products

import (
    "context"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    events "architecture-bricks/pkg/optimistic-locking/business-events/domain"

    "github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    repository domain.ProductRepository
    mapper     Mapper
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{
        repository: NewRepository(pool),
    }, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    if params.IdempotencyKey != "" {
        exists, err := s.repository.ExistsByKey(ctx, params.IdempotencyKey)
        if err != nil {
            return s.mapper.Map(err)
        }
        if exists {
            return nil
        }
    }

    product, err := domain.NewProduct(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    if err := product.Create(params.UserID, params.Name, params.Category, params.Description, params.Price, params.Quantity, params.LowStockThreshold, params.RequirePriceQuantity, params.IdempotencyKey); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    product, err := s.repository.Load(ctx, params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    hasOtherUpdates := params.NewCategory != nil || params.NewDescription != nil ||
        params.NewPrice != nil || params.NewQuantity != nil

    if params.Name != "" {
        if params.Name == product.Name() {
            if !hasOtherUpdates {
                if err := product.UpdateName(params.Name); err != nil {
                    return s.mapper.Map(err)
                }
            }
        } else {
            if err := product.UpdateName(params.Name); err != nil {
                return s.mapper.Map(err)
            }
        }
    }

    if params.NewCategory != nil {
        product.UpdateCategory(*params.NewCategory)
    }
    if params.NewDescription != nil {
        product.UpdateDescription(*params.NewDescription)
    }
    if params.NewPrice != nil {
        if err := product.UpdatePrice(*params.NewPrice); err != nil {
            return s.mapper.Map(err)
        }
    }
    if params.NewQuantity != nil {
        product.UpdateQuantity(*params.NewQuantity)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    product, err := s.repository.Load(ctx, params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    if err := product.UpdatePrice(params.Price); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    product, err := s.repository.Load(ctx, params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product.UpdateQuantity(params.Quantity)

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    product, err := s.repository.Load(ctx, params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    if err := product.Approve(params.ModeratorID, params.Reason); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    product, err := s.repository.Load(ctx, params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    if err := product.Reject(params.ModeratorID, params.Reason); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    product, err := s.repository.Load(ctx, params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    if err := product.Delete(params.UserID, params.Reason); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    product, err := s.repository.Load(ctx, params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product.Restore(params.UserID)

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    product, err := s.repository.Load(ctx, params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    if err := product.Block(params.ModeratorID, params.Reason); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    product, err := s.repository.Load(ctx, params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product.Unblock(params.ModeratorID)

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    product, err := s.repository.Load(ctx, params.ProductID)
    if err != nil {
        return contract.Product{}, s.mapper.Map(err)
    }

    result := mapProductToContract(product)

    if params.IncludeTimestamps {
        createdAt, updatedAt, err := s.repository.LoadTimestamps(ctx, params.ProductID)
        if err != nil {
            return contract.Product{}, s.mapper.Map(err)
        }
        result.CreatedAt = createdAt
        result.UpdatedAt = updatedAt
    }

    return result, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    products, err := s.repository.ListPending(ctx, params.Page, params.Limit)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, mapProductToContract(product))
    }

    return result, nil
}

func mapProductToContract(product *domain.Product) contract.Product {
    return contract.Product{
        ID:              product.ID(),
        Name:            product.Name(),
        UserID:          product.UserID(),
        Category:        product.Category(),
        Price:           product.Price(),
        Quantity:        product.Quantity(),
        Description:     product.Description(),
        Status:          contract.ProductStatus(product.Status()),
        ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
        RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
    }
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    products, err := s.repository.ListRejected(ctx)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, mapProductToContract(product))
    }

    return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    products, err := s.repository.ListFiltered(ctx, domain.ProductStatus(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, mapProductToContract(product))
    }

    return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    products, err := s.repository.SearchByName(ctx, params.Query, params.SearchIn)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, mapProductToContract(product))
    }

    return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := domain.NewProduct(params.ProductID); err != nil {
        return nil, s.mapper.Map(err)
    }

    records, err := s.repository.LoadHistory(ctx, params.ProductID, params.DateFrom, params.DateTo)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    rows := make([]contract.ProductHistoryRow, 0, len(records))
    for _, record := range records {
        row := MapEventToHistoryRow(record.Event)
        if historyEventHasID(record.Event) {
            row.ID = record.ID
        }
        rows = append(rows, row)
    }

    product, err := s.repository.Load(ctx, params.ProductID)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    if product.LowStockThreshold() > 0 && product.Quantity() < product.LowStockThreshold() {
        rows = append(rows, contract.ProductHistoryRow{
            Event:    contract.EventProductQuantityChanged,
            Quantity: product.Quantity(),
        })
    }

    if params.EventType != "" {
        filtered := make([]contract.ProductHistoryRow, 0, len(rows))
        for _, row := range rows {
            if row.Event == params.EventType {
                filtered = append(filtered, row)
            }
        }
        rows = filtered
    }

    return rows, nil
}

// historyEventHasID определяет, имеет ли событие идентификатор в истории.
// Операционные события (изменение цены/количества) отражаются в истории без идентификатора.
func historyEventHasID(event events.Event) bool {
    switch event.Payload().(type) {
    case domain.EventProductPriceChanged, domain.EventProductQuantityChanged:
        return false
    }

    return true
}

// MapEventToHistoryRow переводит доменное событие в строку истории.
func MapEventToHistoryRow(event events.Event) contract.ProductHistoryRow {
    switch payload := event.Payload().(type) {
    case domain.EventProductCreated:
        return contract.ProductHistoryRow{
            Event: contract.EventProductCreated,
            Name:  payload.Name,
        }
    case domain.EventProductUpdated:
        return contract.ProductHistoryRow{
            Event: contract.EventProductUpdated,
            Name:  payload.Name,
        }
    case domain.EventProductApproved:
        reason := contract.ProductApproveReasonModerator
        if payload.Reason != "" {
            reason = contract.ProductApproveReason(payload.Reason)
        }
        return contract.ProductHistoryRow{
            Event:         contract.EventProductApproved,
            ModeratorID:   payload.ModeratorID,
            Name:          payload.Name,
            ApproveReason: reason,
        }
    case domain.EventProductRejected:
        reason := contract.ProductRejectionReasonModerator
        if payload.Reason != "" {
            reason = contract.ProductRejectionReason(payload.Reason)
        }
        return contract.ProductHistoryRow{
            Event:           contract.EventProductRejected,
            ModeratorID:     payload.ModeratorID,
            Name:            payload.Name,
            RejectionReason: reason,
        }
    case domain.EventProductAutoRejected:
        return contract.ProductHistoryRow{
            Event:           contract.EventProductRejected,
            RejectionReason: contract.ProductRejectionReasonAuto,
        }
    case domain.EventProductAutoApproved:
        return contract.ProductHistoryRow{
            Event:         contract.EventProductAutoApproved,
            Name:          payload.Name,
            ApproveReason: contract.ProductApproveReasonAuto,
        }
    case domain.EventProductDeleted:
        return contract.ProductHistoryRow{
            Event:  contract.EventProductDeleted,
            Reason: payload.Reason,
        }
    case domain.EventProductRestored:
        return contract.ProductHistoryRow{
            Event: contract.EventProductRestored,
        }
    case domain.EventProductPriceChanged:
        return contract.ProductHistoryRow{
            Event: contract.EventProductPriceChanged,
            Price: payload.Price,
        }
    case domain.EventProductQuantityChanged:
        return contract.ProductHistoryRow{
            Event:    contract.EventProductQuantityChanged,
            Quantity: payload.Quantity,
        }
    case domain.EventProductCategoryChanged:
        return contract.ProductHistoryRow{
            Event:    contract.ProductEvent(domain.EventTypeProductCategoryChanged),
            Category: payload.Category,
        }
    case domain.EventProductDescriptionChanged:
        return contract.ProductHistoryRow{
            Event: contract.ProductEvent(domain.EventTypeProductDescriptionChanged),
        }
    case domain.EventProductBlocked:
        return contract.ProductHistoryRow{
            Event:       contract.EventProductBlocked,
            ModeratorID: payload.ModeratorID,
            Reason:      payload.Reason,
        }
    case domain.EventProductUnblocked:
        return contract.ProductHistoryRow{
            Event:       contract.EventProductUnblocked,
            ModeratorID: payload.ModeratorID,
        }
    }

    return contract.ProductHistoryRow{}
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    stats, err := s.repository.Statistics(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, s.mapper.Map(err)
    }

    result := contract.ModerationStats{
        PeriodStart:   stats.PeriodStart,
        PeriodEnd:     stats.PeriodEnd,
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
