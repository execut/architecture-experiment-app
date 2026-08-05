package products

import (
    "context"
    "errors"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgxpool"
)

// maxPendingProducts — максимальное число товаров пользователя, ожидающих модерации.
const maxPendingProducts uint64 = 4

var _ contract.Application = (*Service)(nil)

type Service struct {
    repository domain.Repository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{repository: newRepository(pool)}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    product := domain.NewProduct(params.ProductID)
    if err := product.Create(params.UserID, params.Name, params.Category, params.Description, params.IdempotencyKey, params.Price, params.Quantity, params.RequirePriceQuantity); err != nil {
        return mapDomainError(err)
    }

    pendingCount, err := s.repository.CountPendingByUser(ctx, params.UserID)
    if err != nil {
        return mapDomainError(err)
    }
    if pendingCount >= maxPendingProducts {
        return contract.ErrTooManyPendingProducts
    }

    if err := s.repository.Save(ctx, product); err != nil {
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
    case errors.Is(err, domain.ErrProductCannotBeApproved):
        return contract.ErrProductCannotBeApproved
    case errors.Is(err, domain.ErrRejectReasonTooShort):
        return contract.ErrRejectReasonTooShort
    case errors.Is(err, domain.ErrSecondRejectReasonTooShort):
        return contract.ErrSecondRejectReasonTooShort
    case errors.Is(err, domain.ErrProductBlocked):
        return contract.ErrProductBlocked
    default:
        return err
    }
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    product := domain.NewProduct(params.ProductID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Update(params.UserID, params.Name, params.NewCategory, params.NewPrice, params.NewQuantity, params.NewDescription); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    product := domain.NewProduct(params.ProductID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.UpdatePrice(params.UserID, params.Price); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    product := domain.NewProduct(params.ProductID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.UpdateQuantity(params.UserID, params.Quantity); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    product := domain.NewProduct(params.ProductID)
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
    product := domain.NewProduct(params.ProductID)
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
    product := domain.NewProduct(params.ProductID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Delete(params.UserID, params.Reason); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    product := domain.NewProduct(params.ProductID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Restore(params.UserID); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    product := domain.NewProduct(params.ProductID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Block(params.ModeratorID, params.Reason); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    product := domain.NewProduct(params.ProductID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Unblock(params.ModeratorID); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    product := domain.NewProduct(params.ProductID)
    if err := s.repository.Load(ctx, product); err != nil {
        return contract.Product{}, mapDomainError(err)
    }

    result := toContractProduct(product)
    if !params.IncludeTimestamps {
        result.CreatedAt = ""
        result.UpdatedAt = ""
    }

    return result, nil
}

func toContractProduct(product *domain.Product) contract.Product {
    return contract.Product{
        ID:              product.ID(),
        Name:            product.Name(),
        UserID:          product.UserID(),
        Status:          toContractStatus(product.Status()),
        ApproveReason:   toContractApproveReason(product.ApproveReason()),
        RejectionReason: toContractRejectionReason(product.RejectionReason()),
        Category:        product.Category(),
        Price:           product.Price(),
        Quantity:        product.Quantity(),
        Description:     product.Description(),
        CreatedAt:       product.CreatedAt(),
        UpdatedAt:       product.UpdatedAt(),
    }
}

func toContractStatus(status domain.ProductStatus) contract.ProductStatus {
    switch status {
    case domain.ProductStatusPending:
        return contract.ProductStatusPending
    case domain.ProductStatusApproved:
        return contract.ProductStatusApproved
    case domain.ProductStatusRejected:
        return contract.ProductStatusRejected
    case domain.ProductStatusDeleted:
        return contract.ProductStatusDeleted
    case domain.ProductStatusBlocked:
        return contract.ProductStatusBlocked
    default:
        return ""
    }
}

func toContractApproveReason(reason domain.ProductApproveReason) contract.ProductApproveReason {
    if reason == "" {
        return ""
    }

    return contract.ProductApproveReason(reason)
}

func toContractRejectionReason(reason domain.ProductRejectionReason) contract.ProductRejectionReason {
    if reason == "" {
        return ""
    }

    return contract.ProductRejectionReason(reason)
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    products, err := s.repository.PendingProducts(ctx, params.Page, params.Limit)
    if err != nil {
        return nil, mapDomainError(err)
    }

    result := make([]contract.Product, 0, len(products))
    for i := range products {
        result = append(result, toContractProduct(&products[i]))
    }

    return result, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    products, err := s.repository.RejectedProducts(ctx)
    if err != nil {
        return nil, mapDomainError(err)
    }

    result := make([]contract.Product, 0, len(products))
    for i := range products {
        result = append(result, toContractProduct(&products[i]))
    }

    return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    products, err := s.repository.ListProducts(ctx, domain.ProductFilter{
        Status:    string(params.Status),
        Category:  params.Category,
        PriceFrom: params.PriceFrom,
        PriceTo:   params.PriceTo,
        SortBy:    params.SortBy,
        SortOrder: params.SortOrder,
        CreatedFrom: params.CreatedFrom,
        CreatedTo:   params.CreatedTo,
    })
    if err != nil {
        return nil, mapDomainError(err)
    }

    result := make([]contract.Product, 0, len(products))
    for i := range products {
        result = append(result, toContractProduct(&products[i]))
    }

    return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    products, err := s.repository.SearchProducts(ctx, params.Query, params.SearchIn)
    if err != nil {
        return nil, mapDomainError(err)
    }

    result := make([]contract.Product, 0, len(products))
    for i := range products {
        result = append(result, toContractProduct(&products[i]))
    }

    return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    entries, err := s.repository.LoadHistory(ctx, params.ProductID, string(params.EventType), params.DateFrom, params.DateTo)
    if err != nil {
        return nil, mapDomainError(err)
    }

    rows := make([]contract.ProductHistoryRow, 0, len(entries))
    for _, entry := range entries {
        rows = append(rows, contract.ProductHistoryRow{
            ID:              entry.ID,
            Event:           contract.ProductEvent(entry.Event),
            ModeratorID:     entry.ModeratorID,
            Name:            entry.Name,
            ApproveReason:   contract.ProductApproveReason(entry.ApproveReason),
            RejectionReason: contract.ProductRejectionReason(entry.RejectionReason),
            Price:           entry.Price,
            Quantity:        entry.Quantity,
            Reason:          entry.Reason,
        })
    }

    return rows, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    stats, err := s.repository.ModerationStatistics(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, mapDomainError(err)
    }

    result := contract.ModerationStats{
        PeriodStart:   params.DateFrom,
        PeriodEnd:     params.DateTo,
        TotalCreated:  stats.TotalCreated,
        TotalApproved: stats.TotalApproved,
        TotalRejected: stats.TotalRejected,
        ByModerator:   make([]contract.ModeratorStat, 0, len(stats.ByModerator)),
    }
    for _, m := range stats.ByModerator {
        result.ByModerator = append(result.ByModerator, contract.ModeratorStat{
            ModeratorID:   m.ModeratorID,
            TotalApproved: m.TotalApproved,
            TotalRejected: m.TotalRejected,
        })
    }

    return result, nil
}
