package products

import (
    "context"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    repository *Repository
    mapper     Mapper
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    repository, err := NewRepository(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{repository: repository, mapper: Mapper{}}, nil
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

    name, err := domain.NewProductName(params.Name)
    if err != nil {
        return s.mapper.Map(err)
    }

    product := domain.NewProduct(productID)
    if err := product.Create(userID, name, domain.NewProductCategory(params.Category), domain.NewProductPrice(params.Price), domain.NewProductQuantity(params.Quantity), domain.NewProductDescription(params.Description), params.RequirePriceQuantity, params.IdempotencyKey); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.Product{}, s.mapper.Map(err)
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return contract.Product{}, s.mapper.Map(err)
    }

    result := s.toContractProduct(product)
    if params.IncludeTimestamps {
        result.CreatedAt = product.CreatedAt()
        result.UpdatedAt = product.UpdatedAt()
    }

    return result, nil
}

func (s *Service) toContractProduct(product *domain.Product) contract.Product {
    return contract.Product{
        ID:              product.ID().String(),
        Name:            product.Name().Value(),
        UserID:          product.UserID().String(),
        Category:        product.Category().Value(),
        Price:           product.Price().Value(),
        Quantity:        product.Quantity().Value(),
        Description:     product.Description().Value(),
        Status:          contract.ProductStatus(product.Status()),
        ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
        RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
    }
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    name := product.Name()
    if params.Name != "" {
        name, err = domain.NewProductName(params.Name)
        if err != nil {
            return s.mapper.Map(err)
        }
    }

    category := product.Category()
    if params.NewCategory != nil {
        category = domain.NewProductCategory(*params.NewCategory)
    }

    price := product.Price()
    if params.NewPrice != nil {
        price = domain.NewProductPrice(*params.NewPrice)
    }

    quantity := product.Quantity()
    if params.NewQuantity != nil {
        quantity = domain.NewProductQuantity(*params.NewQuantity)
    }

    description := product.Description()
    if params.NewDescription != nil {
        description = domain.NewProductDescription(*params.NewDescription)
    }

    if err := product.Update(name, category, price, quantity, description); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    if err := product.UpdatePrice(domain.NewProductPrice(params.Price)); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product.UpdateQuantity(domain.NewProductQuantity(params.Quantity))

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    reason := domain.ProductApproveReasonModerator
    if params.Reason != "" {
        reason = domain.ProductApproveReason(params.Reason)
    }

    if err := product.Approve(params.ModeratorID, reason); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) hasPreviousRejection(ctx context.Context, productID domain.ProductID) (bool, error) {
    history, err := s.repository.History(ctx, productID, "", "", "")
    if err != nil {
        return false, err
    }

    for _, h := range history {
        if h.Event == domain.ProductEventRejected {
            return true, nil
        }
    }

    return false, nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    reason := domain.ProductRejectionReasonModerator
    if params.Reason != "" {
        repeated, err := s.hasPreviousRejection(ctx, productID)
        if err != nil {
            return s.mapper.Map(err)
        }

        if repeated {
            if err := domain.ValidateSecondRejectReason(params.Reason); err != nil {
                return s.mapper.Map(err)
            }
        } else if err := domain.ValidateRejectReason(params.Reason); err != nil {
            return s.mapper.Map(err)
        }

        reason = domain.ProductRejectionReason(params.Reason)
    }

    if err := product.Reject(params.ModeratorID, reason); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.repository.Load(ctx, productID)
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
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    if err := product.Restore(); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    if err := product.Block(params.Reason); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product.Unblock()

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapper.Map(err)
    }

    return nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    products, err := s.repository.PendingProducts(ctx, params.Page, params.Limit)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, len(products))
    for i, product := range products {
        result[i] = s.toContractProduct(product)
    }

    return result, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    products, err := s.repository.RejectedProducts(ctx)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, len(products))
    for i, product := range products {
        result[i] = s.toContractProduct(product)
    }

    return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    products, err := s.repository.ListProducts(ctx, domain.ProductStatus(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, len(products))
    for i, product := range products {
        result[i] = s.toContractProduct(product)
    }

    return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    products, err := s.repository.SearchProducts(ctx, params.Query, params.SearchIn)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.Product, len(products))
    for i, product := range products {
        result[i] = s.toContractProduct(product)
    }

    return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    history, err := s.repository.History(ctx, productID, string(params.EventType), params.DateFrom, params.DateTo)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    result := make([]contract.ProductHistoryRow, len(history))
    for i, row := range history {
        result[i] = contract.ProductHistoryRow{
            ID:              row.ID,
            Event:           contract.ProductEvent(row.Event),
            ModeratorID:     row.ModeratorID,
            Name:            row.Name,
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
    stats, err := s.repository.ModerationStatistics(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, s.mapper.Map(err)
    }

    byModerator := make([]contract.ModeratorStat, len(stats.ByModerator))
    for i, m := range stats.ByModerator {
        byModerator[i] = contract.ModeratorStat{
            ModeratorID:    m.ModeratorID,
            TotalApproved:  m.TotalApproved,
            TotalRejected:  m.TotalRejected,
            AvgTimeSeconds: m.AvgTimeSeconds,
        }
    }

    return contract.ModerationStats{
        PeriodStart:   stats.PeriodStart,
        PeriodEnd:     stats.PeriodEnd,
        TotalCreated:  stats.TotalCreated,
        TotalApproved: stats.TotalApproved,
        TotalRejected: stats.TotalRejected,
        ByModerator:   byModerator,
    }, nil
}
