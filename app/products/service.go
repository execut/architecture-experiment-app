package products

import (
    "context"
    "errors"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    "github.com/google/uuid"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    productRepository domain.ProductRepository
    mapper            Mapper
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    productRepository, err := NewProductRepository(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{
        productRepository: productRepository,
        mapper:            Mapper{},
    }, nil
}

func (s *Service) Close() {
    s.productRepository.Close()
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

    product, err := domain.NewProduct(productID, userID, params.Name, params.Category, params.Description, params.Price, params.Quantity, params.RequirePriceQuantity, params.IdempotencyKey)
    if err != nil {
        return s.mapper.Map(err)
    }

    events := make([]domain.ProductHistoryRow, 0, 2)

    events = append(events, domain.ProductHistoryRow{
        ID:    uuid.NewString(),
        Event: string(contract.EventProductCreated),
        Name:  product.Name(),
    })

    if !product.AutoRejectIfFraudulent() && product.AutoApproveIfEligible() {
        events = append(events, domain.ProductHistoryRow{
            ID:            uuid.NewString(),
            Event:         string(contract.EventProductAutoApproved),
            Name:          product.Name(),
            ApproveReason: string(domain.ProductApproveReasonAuto),
        })
    }

    err = s.productRepository.Create(ctx, product, events...)

    return s.mapper.Map(err)
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    _, err = domain.NewUserID(params.UserID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.productRepository.Get(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    hasOtherChanges := params.NewCategory != nil || params.NewPrice != nil ||
        params.NewQuantity != nil || params.NewDescription != nil

    if params.Name != "" {
        err = product.Rename(params.Name)
        if err != nil {
            if errors.Is(err, domain.ErrProductNameNotChanged) && hasOtherChanges {
                // имя не изменилось, но обновляются другие поля — продолжаем
            } else {
                return s.mapper.Map(err)
            }
        }
    }
    if params.NewCategory != nil {
        product.ChangeCategory(*params.NewCategory)
    }
    if params.NewPrice != nil {
        err = product.ChangePrice(*params.NewPrice)
        if err != nil {
            return s.mapper.Map(err)
        }
    }
    if params.NewQuantity != nil {
        product.ChangeQuantity(*params.NewQuantity)
    }
    if params.NewDescription != nil {
        product.ChangeDescription(*params.NewDescription)
    }

    product.AutoRejectIfFraudulent()

    events := []domain.ProductHistoryRow{
        {
            ID:    uuid.NewString(),
            Event: string(contract.EventProductUpdated),
            Name:  product.Name(),
        },
    }

    err = s.productRepository.Update(ctx, product, events...)

    return s.mapper.Map(err)
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    _, err = domain.NewUserID(params.UserID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.productRepository.Get(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    err = product.ChangePrice(params.Price)
    if err != nil {
        return s.mapper.Map(err)
    }

    events := []domain.ProductHistoryRow{
        {
            ID:    uuid.NewString(),
            Event: string(contract.EventProductPriceChanged),
            Price: product.Price(),
        },
    }

    err = s.productRepository.Update(ctx, product, events...)

    return s.mapper.Map(err)
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    _, err = domain.NewUserID(params.UserID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.productRepository.Get(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product.ChangeQuantity(params.Quantity)

    events := []domain.ProductHistoryRow{
        {
            ID:       uuid.NewString(),
            Event:    string(contract.EventProductQuantityChanged),
            Quantity: product.Quantity(),
        },
    }

    err = s.productRepository.Update(ctx, product, events...)

    return s.mapper.Map(err)
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    _, err = domain.NewUserID(params.ModeratorID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.productRepository.Get(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    err = product.Approve(params.ModeratorID, params.Reason)
    if err != nil {
        return s.mapper.Map(err)
    }

    events := []domain.ProductHistoryRow{
        {
            ID:            uuid.NewString(),
            Event:         string(contract.EventProductApproved),
            Name:          product.Name(),
            ModeratorID:   params.ModeratorID,
            ApproveReason: string(product.ApproveReason()),
        },
    }

    err = s.productRepository.Update(ctx, product, events...)

    return s.mapper.Map(err)
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    _, err = domain.NewUserID(params.ModeratorID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.productRepository.Get(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    history, err := s.productRepository.GetHistory(ctx, productID, string(contract.EventProductRejected), "", "")
    if err != nil {
        return s.mapper.Map(err)
    }

    err = product.Reject(params.ModeratorID, params.Reason, len(history) > 0)
    if err != nil {
        return s.mapper.Map(err)
    }

    events := []domain.ProductHistoryRow{
        {
            ID:              uuid.NewString(),
            Event:           string(contract.EventProductRejected),
            Name:            product.Name(),
            ModeratorID:     params.ModeratorID,
            RejectionReason: string(product.RejectionReason()),
        },
    }

    err = s.productRepository.Update(ctx, product, events...)

    return s.mapper.Map(err)
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    _, err = domain.NewUserID(params.UserID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.productRepository.Get(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    err = product.Delete(params.UserID)
    if err != nil {
        return s.mapper.Map(err)
    }

    events := []domain.ProductHistoryRow{
        {
            ID:     uuid.NewString(),
            Event:  string(contract.EventProductDeleted),
            Name:   product.Name(),
            Reason: params.Reason,
        },
    }

    err = s.productRepository.Update(ctx, product, events...)

    return s.mapper.Map(err)
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    _, err = domain.NewUserID(params.UserID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.productRepository.Get(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product.Restore()

    events := []domain.ProductHistoryRow{
        {
            ID:    uuid.NewString(),
            Event: string(contract.EventProductRestored),
            Name:  product.Name(),
        },
    }

    err = s.productRepository.Update(ctx, product, events...)

    return s.mapper.Map(err)
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    _, err = domain.NewUserID(params.ModeratorID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.productRepository.Get(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    err = product.Block(params.ModeratorID)
    if err != nil {
        return s.mapper.Map(err)
    }

    events := []domain.ProductHistoryRow{
        {
            ID:     uuid.NewString(),
            Event:  string(contract.EventProductBlocked),
            Name:   product.Name(),
            Reason: params.Reason,
        },
    }

    err = s.productRepository.Update(ctx, product, events...)

    return s.mapper.Map(err)
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    _, err = domain.NewUserID(params.ModeratorID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.productRepository.Get(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product.Unblock(params.ModeratorID)

    events := []domain.ProductHistoryRow{
        {
            ID:    uuid.NewString(),
            Event: string(contract.EventProductUnblocked),
            Name:  product.Name(),
        },
    }

    err = s.productRepository.Update(ctx, product, events...)

    return s.mapper.Map(err)
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.Product{}, s.mapper.Map(err)
    }

    product, err := s.productRepository.Get(ctx, productID)
    if err != nil {
        return contract.Product{}, s.mapper.Map(err)
    }

    result := s.mapProduct(product)
    if params.IncludeTimestamps {
        result.CreatedAt = product.CreatedAt()
        result.UpdatedAt = product.UpdatedAt()
    }

    return result, nil
}

func (s *Service) mapProduct(product *domain.Product) contract.Product {
    return contract.Product{
        ID:              product.ID().String(),
        Name:            product.Name(),
        UserID:          product.UserID().String(),
        Status:          contract.ProductStatus(product.Status()),
        Category:        product.Category(),
        Description:     product.Description(),
        Price:           product.Price(),
        Quantity:        product.Quantity(),
        ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
        RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
    }
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    products, err := s.productRepository.ListPending(ctx, params.Page, params.Limit)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, len(products))
    for i, product := range products {
        result[i] = s.mapProduct(product)
    }

    return result, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    products, err := s.productRepository.ListRejected(ctx)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, len(products))
    for i, product := range products {
        result[i] = s.mapProduct(product)
    }

    return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    products, err := s.productRepository.List(ctx, domain.ProductListParams{
        Status:    domain.ProductStatus(params.Status),
        Category:  params.Category,
        PriceFrom:   params.PriceFrom,
        PriceTo:     params.PriceTo,
        CreatedFrom: params.CreatedFrom,
        CreatedTo:   params.CreatedTo,
        SortBy:      params.SortBy,
        SortOrder:   params.SortOrder,
    })
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, len(products))
    for i, product := range products {
        result[i] = s.mapProduct(product)
    }

    return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    products, err := s.productRepository.SearchByName(ctx, params.Query, params.SearchIn)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, len(products))
    for i, product := range products {
        result[i] = s.mapProduct(product)
    }

    return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    history, err := s.productRepository.GetHistory(ctx, productID, string(params.EventType), params.DateFrom, params.DateTo)
    if err != nil {
        return nil, s.mapper.Map(err)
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
            Reason:          row.Reason,
            Price:           row.Price,
            Quantity:        row.Quantity,
        }
        if row.Event == string(contract.EventProductPriceChanged) ||
            row.Event == string(contract.EventProductQuantityChanged) {
            result[i].ID = ""
        }
    }

    return result, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    stats, err := s.productRepository.ModerationStats(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, s.mapper.Map(err)
    }

    byModerator := make([]contract.ModeratorStat, len(stats.ByModerator))
    for i, m := range stats.ByModerator {
        byModerator[i] = contract.ModeratorStat{
            ModeratorID:    m.ModeratorID,
            TotalApproved:  uint64(m.TotalApproved),
            TotalRejected:  uint64(m.TotalRejected),
            AvgTimeSeconds: m.AvgTimeSeconds,
        }
    }

    return contract.ModerationStats{
        PeriodStart:   params.DateFrom,
        PeriodEnd:     params.DateTo,
        TotalCreated:  uint64(stats.Created),
        TotalApproved: uint64(stats.Approved),
        TotalRejected: uint64(stats.Rejected),
        ByModerator:   byModerator,
    }, nil
}
