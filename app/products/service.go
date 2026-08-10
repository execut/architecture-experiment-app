package products

import (
    "context"
    "time"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    repo   domain.ProductRepository
    mapper *ErrorMapper
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    repo, err := NewProductRepository(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{
        repo:   repo,
        mapper: NewErrorMapper(),
    }, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    if params.IdempotencyKey != "" {
        exists, err := s.repo.ExistsByIdempotencyKey(ctx, params.IdempotencyKey)
        if err != nil {
            return err
        }
        if exists {
            return nil
        }
    }

    id, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    userID, err := domain.NewUserID(params.UserID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product := domain.NewProduct(id)
    product.SetIdempotencyKey(params.IdempotencyKey)

    if err := product.Create(userID, params.Name, params.Category, params.Price, params.Quantity, params.RequirePriceQuantity, params.Description); err != nil {
        return s.mapper.Map(err)
    }

    if err := s.repo.Save(ctx, product); err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    id, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product := domain.NewProduct(id)

    if err := s.repo.Load(ctx, product); err != nil {
        return err
    }

    if err := product.UpdateDetails(params.Name, params.NewCategory, params.NewPrice, params.NewDescription, params.NewQuantity); err != nil {
        return s.mapper.Map(err)
    }

    return s.repo.Save(ctx, product)
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    id, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product := domain.NewProduct(id)

    if err := s.repo.Load(ctx, product); err != nil {
        return err
    }

    if err := product.UpdatePrice(params.Price); err != nil {
        return s.mapper.Map(err)
    }

    return s.repo.Save(ctx, product)
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    id, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product := domain.NewProduct(id)

    if err := s.repo.Load(ctx, product); err != nil {
        return err
    }

    if err := product.UpdateQuantity(params.Quantity); err != nil {
        return s.mapper.Map(err)
    }

    return s.repo.Save(ctx, product)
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

    product := domain.NewProduct(id)

    if err := s.repo.Load(ctx, product); err != nil {
        return err
    }

    reason := domain.ProductApproveReasonModerator
    if params.Reason != "" {
        reason = domain.ProductApproveReason(params.Reason)
    }

    if err := product.Approve(moderatorID, reason); err != nil {
        return s.mapper.Map(err)
    }

    return s.repo.Save(ctx, product)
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

    product := domain.NewProduct(id)

    if err := s.repo.Load(ctx, product); err != nil {
        return err
    }

    rejectionCount, err := s.repo.CountRejections(ctx, id)
    if err != nil {
        return err
    }

    isRepeated := rejectionCount > 0

    if err := product.Reject(moderatorID, domain.ProductRejectionReason(params.Reason), isRepeated); err != nil {
        return s.mapper.Map(err)
    }

    return s.repo.Save(ctx, product)
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    id, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product := domain.NewProduct(id)

    if err := s.repo.Load(ctx, product); err != nil {
        return err
    }

    if err := product.Delete(params.Reason); err != nil {
        return s.mapper.Map(err)
    }

    return s.repo.Save(ctx, product)
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    id, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product := domain.NewProduct(id)

    if err := s.repo.Load(ctx, product); err != nil {
        return err
    }

    if err := product.Restore(); err != nil {
        return s.mapper.Map(err)
    }

    return s.repo.Save(ctx, product)
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    id, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product := domain.NewProduct(id)

    if err := s.repo.Load(ctx, product); err != nil {
        return err
    }

    if err := product.Block(params.Reason); err != nil {
        return s.mapper.Map(err)
    }

    return s.repo.Save(ctx, product)
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    id, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return s.mapper.Map(err)
    }

    product := domain.NewProduct(id)

    if err := s.repo.Load(ctx, product); err != nil {
        return err
    }

    if err := product.Unblock(); err != nil {
        return s.mapper.Map(err)
    }

    return s.repo.Save(ctx, product)
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    id, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.Product{}, s.mapper.Map(err)
    }

    product := domain.NewProduct(id)

    if err := s.repo.Load(ctx, product); err != nil {
        return contract.Product{}, err
    }

    result := contract.Product{
        ID:              product.ID().String(),
        Name:            product.Name(),
        UserID:          product.UserID().String(),
        Status:          contract.ProductStatus(product.Status()),
        ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
        RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
        Category:        product.Category(),
        Price:           product.Price(),
        Quantity:        product.Quantity(),
        Description:     product.Description(),
    }

    if params.IncludeTimestamps {
        result.CreatedAt = product.CreatedAt().Format(time.RFC3339)
        result.UpdatedAt = product.UpdatedAt().Format(time.RFC3339)
    }

    return result, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    limit := int(params.Limit)
    offset := 0
    if params.Limit > 0 {
        page := params.Page
        if page == 0 {
            page = 1
        }
        offset = int((page - 1) * params.Limit)
    }

    products, err := s.repo.PendingProducts(ctx, limit, offset)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, contract.Product{
            ID:     product.ID().String(),
            Name:   product.Name(),
            UserID: product.UserID().String(),
            Status: contract.ProductStatus(product.Status()),
        })
    }

    return result, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    products, err := s.repo.RejectedProducts(ctx)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, contract.Product{
            ID:              product.ID().String(),
            Name:            product.Name(),
            UserID:          product.UserID().String(),
            Status:          contract.ProductStatus(product.Status()),
            RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
            Category:        product.Category(),
            Price:           product.Price(),
            Quantity:        product.Quantity(),
            Description:     product.Description(),
        })
    }

    return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    products, err := s.repo.ListProducts(ctx, domain.ProductStatus(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, contract.Product{
            ID:              product.ID().String(),
            Name:            product.Name(),
            UserID:          product.UserID().String(),
            Status:          contract.ProductStatus(product.Status()),
            ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
            RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
            Category:        product.Category(),
            Price:           product.Price(),
            Quantity:        product.Quantity(),
            Description:     product.Description(),
        })
    }

    return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    products, err := s.repo.SearchProducts(ctx, params.Query, params.SearchIn)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, contract.Product{
            ID:              product.ID().String(),
            Name:            product.Name(),
            UserID:          product.UserID().String(),
            Status:          contract.ProductStatus(product.Status()),
            ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
            RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
            Category:        product.Category(),
            Price:           product.Price(),
            Quantity:        product.Quantity(),
            Description:     product.Description(),
        })
    }

    return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    id, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return nil, s.mapper.Map(err)
    }

    rows, err := s.repo.History(ctx, id, string(params.EventType), params.DateFrom, params.DateTo)
    if err != nil {
        return nil, err
    }

    history := make([]contract.ProductHistoryRow, 0, len(rows))
    for _, row := range rows {
        history = append(history, contract.ProductHistoryRow{
            ID:              row.ID,
            Event:           contract.ProductEvent(row.Event),
            ModeratorID:     row.ModeratorID,
            Name:            row.Name,
            ApproveReason:   contract.ProductApproveReason(row.ApproveReason),
            RejectionReason: contract.ProductRejectionReason(row.RejectionReason),
            Price:           row.Price,
            Quantity:        row.Quantity,
            Reason:          row.Reason,
        })
    }

    return history, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    stats, err := s.repo.ModerationStatistics(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, err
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
        PeriodStart:   stats.PeriodStart,
        PeriodEnd:     stats.PeriodEnd,
        TotalCreated:  stats.TotalCreated,
        TotalApproved: stats.TotalApproved,
        TotalRejected: stats.TotalRejected,
        ByModerator:   byModerator,
    }, nil
}
