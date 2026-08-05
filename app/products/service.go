package products

import (
    "context"
    "errors"
    "time"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    "github.com/google/uuid"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    repository domain.Repository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    repository, err := NewRepository(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{repository: repository}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    product, err := domain.NewProduct(params.ProductID, params.UserID, params.Name, params.Category, params.Description, params.Price, params.Quantity, params.LowStockThreshold, params.RequirePriceQuantity, params.IdempotencyKey)
    if err != nil {
        return mapCreateProductError(err)
    }

    if domain.ShouldAutoApprove(product.Name, product.Price) {
        if err := product.Approve(domain.ProductApproveReasonAuto, ""); err != nil {
            return mapCreateProductError(err)
        }
    }

    if product.Status == domain.ProductStatusPending {
        count, err := s.repository.CountPendingByUser(ctx, params.UserID)
        if err != nil {
            return err
        }

        if count >= 4 {
            return contract.ErrTooManyPendingProducts
        }
    }

    if err := s.repository.Create(ctx, product); err != nil {
        return mapCreateProductError(err)
    }

    return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    product, err := s.repository.GetByID(ctx, params.ProductID)
    if err != nil {
        return mapUpdateProductError(err)
    }

    if err := product.UpdateDetails(params.Name, params.NewCategory, params.NewPrice, params.NewQuantity, params.NewDescription); err != nil {
        return mapUpdateProductError(err)
    }

    if err := s.repository.Update(ctx, product); err != nil {
        return mapUpdateProductError(err)
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    product, err := s.repository.GetByID(ctx, params.ProductID)
    if err != nil {
        return mapUpdateProductPriceError(err)
    }

    if err := product.UpdatePrice(params.Price); err != nil {
        return mapUpdateProductPriceError(err)
    }

    if err := s.repository.Update(ctx, product); err != nil {
        return mapUpdateProductPriceError(err)
    }

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    product, err := s.repository.GetByID(ctx, params.ProductID)
    if err != nil {
        return mapUpdateProductQuantityError(err)
    }

    product.UpdateQuantity(params.Quantity)

    if err := s.repository.Update(ctx, product); err != nil {
        return mapUpdateProductQuantityError(err)
    }

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    product, err := s.repository.GetByID(ctx, params.ProductID)
    if err != nil {
        return mapApproveProductError(err)
    }

    reason := domain.ProductApproveReasonModerator
    if params.Reason != "" {
        reason = domain.ProductApproveReason(params.Reason)
    }

    if err := product.Approve(reason, params.ModeratorID); err != nil {
        return mapApproveProductError(err)
    }

    if err := s.repository.Update(ctx, product); err != nil {
        return mapApproveProductError(err)
    }

    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    product, err := s.repository.GetByID(ctx, params.ProductID)
    if err != nil {
        return mapRejectProductError(err)
    }

    reason := domain.ProductRejectionReasonModerator
    if params.Reason != "" {
        history, err := s.repository.GetHistory(ctx, params.ProductID, domain.EventProductRejected, "", "")
        if err != nil {
            return mapRejectProductError(err)
        }

        if err := domain.ValidateSecondRejectReason(params.Reason, len(history) > 0); err != nil {
            return mapRejectProductError(err)
        }

        if err := domain.ValidateRejectReason(params.Reason); err != nil {
            return mapRejectProductError(err)
        }

        reason = domain.ProductRejectionReason(params.Reason)
    }

    if err := product.Reject(reason, params.ModeratorID); err != nil {
        return mapRejectProductError(err)
    }

    if err := s.repository.Update(ctx, product); err != nil {
        return mapRejectProductError(err)
    }

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    product, err := s.repository.GetByID(ctx, params.ProductID)
    if err != nil {
        return mapDeleteProductError(err)
    }

    if err := product.Delete(params.Reason); err != nil {
        return mapDeleteProductError(err)
    }

    if err := s.repository.Update(ctx, product); err != nil {
        return mapDeleteProductError(err)
    }

    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    product, err := s.repository.GetByID(ctx, params.ProductID)
    if err != nil {
        return mapRestoreProductError(err)
    }

    product.Restore()

    if err := s.repository.Update(ctx, product); err != nil {
        return mapRestoreProductError(err)
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    product, err := s.repository.GetByID(ctx, params.ProductID)
    if err != nil {
        return mapBlockProductError(err)
    }

    if err := product.Block(params.Reason); err != nil {
        return mapBlockProductError(err)
    }

    if err := s.repository.Update(ctx, product); err != nil {
        return mapBlockProductError(err)
    }

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    product, err := s.repository.GetByID(ctx, params.ProductID)
    if err != nil {
        return mapUnblockProductError(err)
    }

    product.Unblock()

    if err := s.repository.Update(ctx, product); err != nil {
        return mapUnblockProductError(err)
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    product, err := s.repository.GetByID(ctx, params.ProductID)
    if err != nil {
        return contract.Product{}, mapGetProductError(err)
    }

    result := mapProduct(*product)
    if params.IncludeTimestamps {
        result.CreatedAt = product.CreatedAt.Format(time.RFC3339)
        result.UpdatedAt = product.UpdatedAt.Format(time.RFC3339)
    }

    return result, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    products, err := s.repository.ListPending(ctx, params.Page, params.Limit)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, mapProduct(product))
    }

    return result, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    products, err := s.repository.ListRejected(ctx)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, mapProduct(product))
    }

    return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    products, err := s.repository.ListByStatus(ctx, domain.ProductStatus(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, mapProduct(product))
    }

    return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    products, err := s.repository.SearchByName(ctx, params.Query, params.SearchIn)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, mapProduct(product))
    }

    return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    events, err := s.repository.GetHistory(ctx, params.ProductID, domain.EventType(params.EventType), params.DateFrom, params.DateTo)
    if err != nil {
        return nil, err
    }

    rows := make([]contract.ProductHistoryRow, 0, len(events))
    for _, event := range events {
        rows = append(rows, contract.ProductHistoryRow{
            ID:              event.ID,
            Event:           contract.ProductEvent(event.Type),
            ModeratorID:     event.ModeratorID,
            Name:            event.Name,
            ApproveReason:   contract.ProductApproveReason(event.ApproveReason),
            RejectionReason: contract.ProductRejectionReason(event.RejectionReason),
            Quantity:        event.Quantity,
            Price:           event.Price,
            Reason:          event.Reason,
        })
    }

    return rows, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    created, approved, rejected, err := s.repository.ModerationStats(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    moderatorStats, err := s.repository.ModerationStatsByModerator(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    byModerator := make([]contract.ModeratorStat, 0, len(moderatorStats))
    for _, stat := range moderatorStats {
        byModerator = append(byModerator, contract.ModeratorStat{
            ModeratorID:    stat.ModeratorID,
            TotalApproved:  stat.TotalApproved,
            TotalRejected:  stat.TotalRejected,
            AvgTimeSeconds: 0,
        })
    }

    return contract.ModerationStats{
        PeriodStart:   params.DateFrom,
        PeriodEnd:     params.DateTo,
        TotalCreated:  created,
        TotalApproved: approved,
        TotalRejected: rejected,
        ByModerator:   byModerator,
    }, nil
}

func mapCreateProductError(err error) error {
    switch {
    case errors.Is(err, domain.ErrInvalidProductID):
        return contract.ErrInvalidProductID
    case errors.Is(err, domain.ErrInvalidUserID):
        return contract.ErrInvalidUserID
    case errors.Is(err, domain.ErrProductNameRequired):
        return contract.ErrProductNameRequired
    case errors.Is(err, domain.ErrProductAlreadyExists):
        return contract.ErrProductAlreadyExists
    case errors.Is(err, domain.ErrProductPriceRequired):
        return contract.ErrProductPriceRequired
    case errors.Is(err, domain.ErrProductQuantityRequired):
        return contract.ErrProductQuantityRequired
    case errors.Is(err, domain.ErrProductNameTooLong):
        return contract.ErrProductNameTooLong
    default:
        return err
    }
}
func mapGetProductError(err error) error {
    if errors.Is(err, domain.ErrProductNotFound) {
        return contract.ErrProductNotFound
    }

    return err
}

func mapUpdateProductPriceError(err error) error {
    switch {
    case errors.Is(err, domain.ErrProductNotFound):
        return contract.ErrProductNotFound
    case errors.Is(err, domain.ErrProductPriceExceeded):
        return contract.ErrProductPriceExceeded
    case errors.Is(err, domain.ErrProductAlreadyChanged):
        return contract.ErrProductAlreadyChanged
    default:
        return err
    }
}

func mapUpdateProductQuantityError(err error) error {
    switch {
    case errors.Is(err, domain.ErrProductNotFound):
        return contract.ErrProductNotFound
    case errors.Is(err, domain.ErrProductAlreadyChanged):
        return contract.ErrProductAlreadyChanged
    default:
        return err
    }
}

func mapProduct(product domain.Product) contract.Product {
    return contract.Product{
        ID:              product.ID,
        Name:            product.Name,
        UserID:          product.UserID,
        Status:          contract.ProductStatus(product.Status),
        ApproveReason:   contract.ProductApproveReason(product.ApproveReason),
        RejectionReason: contract.ProductRejectionReason(product.RejectionReason),
        Category:        product.Category,
        Price:           product.Price,
        Quantity:          product.Quantity,
        LowStockThreshold: product.LowStockThreshold,
        Description:       product.Description,
    }
}

func mapUpdateProductError(err error) error {
    switch {
    case errors.Is(err, domain.ErrProductNotFound):
        return contract.ErrProductNotFound
    case errors.Is(err, domain.ErrProductNameNotChanged):
        return contract.ErrProductNameNotChanged
    case errors.Is(err, domain.ErrProductAlreadyChanged):
        return contract.ErrProductAlreadyChanged
    default:
        return err
    }
}

func mapApproveProductError(err error) error {
    switch {
    case errors.Is(err, domain.ErrProductNotFound):
        return contract.ErrProductNotFound
    case errors.Is(err, domain.ErrProductAlreadyApproved):
        return contract.ErrProductAlreadyApproved
    case errors.Is(err, domain.ErrSelfModeration):
        return contract.ErrSelfModeration
    case errors.Is(err, domain.ErrProductCannotBeApproved):
        return contract.ErrProductCannotBeApproved
    case errors.Is(err, domain.ErrProductAlreadyChanged):
        return contract.ErrProductAlreadyChanged
    default:
        return err
    }
}

func mapRejectProductError(err error) error {
    switch {
    case errors.Is(err, domain.ErrProductNotFound):
        return contract.ErrProductNotFound
    case errors.Is(err, domain.ErrProductAlreadyRejected):
        return contract.ErrProductAlreadyRejected
    case errors.Is(err, domain.ErrRejectReasonRequired):
        return contract.ErrRejectReasonRequired
    case errors.Is(err, domain.ErrRejectReasonTooShort):
        return contract.ErrRejectReasonTooShort
    case errors.Is(err, domain.ErrSecondRejectReasonTooShort):
        return contract.ErrSecondRejectReasonTooShort
    case errors.Is(err, domain.ErrProductAlreadyChanged):
        return contract.ErrProductAlreadyChanged
    default:
        return err
    }
}

func mapDeleteProductError(err error) error {
    switch {
    case errors.Is(err, domain.ErrProductNotFound):
        return contract.ErrProductNotFound
    case errors.Is(err, domain.ErrProductAlreadyDeleted):
        return contract.ErrProductAlreadyDeleted
    case errors.Is(err, domain.ErrProductBlocked):
        return contract.ErrProductBlocked
    case errors.Is(err, domain.ErrProductAlreadyChanged):
        return contract.ErrProductAlreadyChanged
    default:
        return err
    }
}

func mapRestoreProductError(err error) error {
    switch {
    case errors.Is(err, domain.ErrProductNotFound):
        return contract.ErrProductNotFound
    case errors.Is(err, domain.ErrProductAlreadyChanged):
        return contract.ErrProductAlreadyChanged
    default:
        return err
    }
}

func mapBlockProductError(err error) error {
    switch {
    case errors.Is(err, domain.ErrProductNotFound):
        return contract.ErrProductNotFound
    case errors.Is(err, domain.ErrProductNotDeleted):
        return contract.ErrProductNotDeleted
    case errors.Is(err, domain.ErrProductAlreadyChanged):
        return contract.ErrProductAlreadyChanged
    default:
        return err
    }
}

func mapUnblockProductError(err error) error {
    switch {
    case errors.Is(err, domain.ErrProductNotFound):
        return contract.ErrProductNotFound
    case errors.Is(err, domain.ErrProductAlreadyChanged):
        return contract.ErrProductAlreadyChanged
    default:
        return err
    }
}
