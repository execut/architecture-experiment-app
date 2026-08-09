package products

import (
    "context"
    "errors"
    "strconv"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    productRepo domain.ProductRepository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{
        productRepo: NewProductRepository(pool),
    }, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    product, err := domain.NewProduct(params.ProductID, params.UserID, params.Name, params.Category)
    if err != nil {
        return mapError(err)
    }
    product.SetPrice(params.Price)
    product.SetQuantity(params.Quantity)
    product.SetLowStockThreshold(params.LowStockThreshold)
    product.SetDescription(params.Description)
    product.SetIdempotencyKey(params.IdempotencyKey)

    if err := product.EnsurePriceQuantity(params.RequirePriceQuantity); err != nil {
        return mapError(err)
    }

    if product.ShouldAutoReject() {
        if err := product.AutoReject(); err != nil {
            return mapError(err)
        }
    } else if product.ShouldAutoApprove() {
        if err := product.AutoApprove(); err != nil {
            return mapError(err)
        }
    }

    if err := s.productRepo.Create(ctx, product); err != nil {
        return mapError(err)
    }

    return nil
}

func mapError(err error) error {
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
    case errors.Is(err, domain.ErrRejectReasonTooShort):
        return contract.ErrRejectReasonTooShort
    case errors.Is(err, domain.ErrSecondRejectReasonTooShort):
        return contract.ErrSecondRejectReasonTooShort
    case errors.Is(err, domain.ErrProductNotDeleted):
        return contract.ErrProductNotDeleted
    case errors.Is(err, domain.ErrProductBlocked):
        return contract.ErrProductBlocked
    case errors.Is(err, domain.ErrProductCannotBeApproved):
        return contract.ErrProductCannotBeApproved
    default:
        return err
    }
}

func mapProduct(product *domain.Product) contract.Product {
    return contract.Product{
        ID:              product.ID,
        Name:            product.Name,
        UserID:          product.UserID,
        Category:        product.Category,
        Price:           product.Price,
        Quantity:        product.Quantity,
        Description:     product.Description,
        Status:          contract.ProductStatus(product.Status),
        ApproveReason:   contract.ProductApproveReason(product.ApproveReason),
        RejectionReason: contract.ProductRejectionReason(product.RejectionReason),
    }
}

func mapProducts(products []domain.Product) []contract.Product {
    result := make([]contract.Product, 0, len(products))
    for i := range products {
        result = append(result, mapProduct(&products[i]))
    }

    return result
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    product, err := s.productRepo.Get(ctx, params.ProductID)
    if err != nil {
        return mapError(err)
    }

    expectedVersion := product.Version

    hasOtherChanges := params.NewCategory != nil || params.NewPrice != nil || params.NewDescription != nil

    if params.Name != product.Name {
        if err := product.UpdateName(params.Name); err != nil {
            return mapError(err)
        }
    } else if !hasOtherChanges {
        return mapError(domain.ErrProductNameNotChanged)
    }

    if params.NewCategory != nil {
        product.SetCategory(*params.NewCategory)
    }
    if params.NewPrice != nil {
        product.SetPrice(*params.NewPrice)
    }
    if params.NewDescription != nil {
        product.SetDescription(*params.NewDescription)
        if product.ShouldAutoReject() {
            if err := product.AutoReject(); err != nil {
                return mapError(err)
            }
        }
    }

    if err := s.productRepo.Update(ctx, product, expectedVersion); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.AddEvent(ctx, product.ID, domain.EventProductUpdated, map[string]string{
        "name": product.Name,
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    product, err := s.productRepo.Get(ctx, params.ProductID)
    if err != nil {
        return mapError(err)
    }

    expectedVersion := product.Version
    oldPrice := product.Price
    product.SetPrice(params.Price)

    if err := product.ValidatePriceLimit(); err != nil {
        return mapError(err)
    }

    product.MaybeReturnToModeration(oldPrice)

    if err := s.productRepo.Update(ctx, product, expectedVersion); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.AddEvent(ctx, product.ID, domain.EventProductPriceChanged, map[string]string{
        "price": strconv.FormatUint(product.Price, 10),
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    product, err := s.productRepo.Get(ctx, params.ProductID)
    if err != nil {
        return mapError(err)
    }

    expectedVersion := product.Version
    product.SetQuantity(params.Quantity)

    if err := s.productRepo.Update(ctx, product, expectedVersion); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.AddEvent(ctx, product.ID, domain.EventProductQuantityChanged, map[string]string{
        "quantity": strconv.FormatUint(product.Quantity, 10),
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    product, err := s.productRepo.Get(ctx, params.ProductID)
    if err != nil {
        return mapError(err)
    }

    expectedVersion := product.Version
    if err := product.Approve(params.ModeratorID, params.Reason); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.Update(ctx, product, expectedVersion); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.AddEvent(ctx, product.ID, domain.EventProductApproved, map[string]string{
        "name":           product.Name,
        "approve_reason": string(product.ApproveReason),
        "moderator_id":   params.ModeratorID,
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    product, err := s.productRepo.Get(ctx, params.ProductID)
    if err != nil {
        return mapError(err)
    }

    events, err := s.productRepo.LoadEvents(ctx, params.ProductID, domain.EventProductRejected, "", "")
    if err != nil {
        return err
    }
    isRepeat := len(events) > 0

    expectedVersion := product.Version
    if err := product.Reject(params.Reason, isRepeat); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.Update(ctx, product, expectedVersion); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.AddEvent(ctx, product.ID, domain.EventProductRejected, map[string]string{
        "name":             product.Name,
        "rejection_reason": string(product.RejectionReason),
        "moderator_id":     params.ModeratorID,
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    product, err := s.productRepo.Get(ctx, params.ProductID)
    if err != nil {
        return mapError(err)
    }

    expectedVersion := product.Version
    if err := product.Delete(); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.Update(ctx, product, expectedVersion); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.AddEvent(ctx, product.ID, domain.EventProductDeleted, map[string]string{
        "reason": params.Reason,
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    product, err := s.productRepo.Get(ctx, params.ProductID)
    if err != nil {
        return mapError(err)
    }

    expectedVersion := product.Version
    if err := product.Restore(); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.Update(ctx, product, expectedVersion); err != nil {
        return mapError(err)
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    product, err := s.productRepo.Get(ctx, params.ProductID)
    if err != nil {
        return mapError(err)
    }

    expectedVersion := product.Version
    if err := product.Block(); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.Update(ctx, product, expectedVersion); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.AddEvent(ctx, product.ID, domain.EventProductBlocked, map[string]string{
        "reason": params.Reason,
    }); err != nil {
        return err
    }

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    product, err := s.productRepo.Get(ctx, params.ProductID)
    if err != nil {
        return mapError(err)
    }

    expectedVersion := product.Version
    if err := product.Unblock(); err != nil {
        return mapError(err)
    }

    if err := s.productRepo.Update(ctx, product, expectedVersion); err != nil {
        return mapError(err)
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    product, err := s.productRepo.Get(ctx, params.ProductID)
    if err != nil {
        return contract.Product{}, mapError(err)
    }

    result := mapProduct(product)
    if params.IncludeTimestamps {
        result.CreatedAt = product.CreatedAt
        result.UpdatedAt = product.UpdatedAt
    }

    return result, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    products, err := s.productRepo.ListByStatusWithPagination(ctx, domain.ProductStatusPending, params.Page, params.Limit)
    if err != nil {
        return nil, err
    }

    return mapProducts(products), nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    products, err := s.productRepo.ListByStatus(ctx, domain.ProductStatusRejected)
    if err != nil {
        return nil, err
    }

    return mapProducts(products), nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    products, err := s.productRepo.List(ctx, domain.ProductStatus(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
    if err != nil {
        return nil, err
    }

    return mapProducts(products), nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    products, err := s.productRepo.Search(ctx, params.Query, params.SearchIn)
    if err != nil {
        return nil, err
    }

    return mapProducts(products), nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if err := uuid.Validate(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    events, err := s.productRepo.LoadEvents(ctx, params.ProductID, domain.ProductEventType(params.EventType), params.DateFrom, params.DateTo)
    if err != nil {
        return nil, err
    }

    rows := make([]contract.ProductHistoryRow, 0, len(events))
    for _, event := range events {
        row := contract.ProductHistoryRow{
            Event:           contract.ProductEvent(event.Event),
            ModeratorID:     event.ModeratorID,
            Name:            event.Name,
            ApproveReason:   contract.ProductApproveReason(event.ApproveReason),
            RejectionReason: contract.ProductRejectionReason(event.RejectionReason),
            Quantity:        event.Quantity,
            Price:           event.Price,
            Reason:          event.Reason,
        }

        if event.Event != domain.EventProductQuantityChanged && event.Event != domain.EventProductPriceChanged {
            row.ID = event.ID
        }

        rows = append(rows, row)
    }

    return rows, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    stats, err := s.productRepo.ModerationStats(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    return contract.ModerationStats{
        PeriodStart:   params.DateFrom,
        PeriodEnd:     params.DateTo,
        TotalCreated:  stats.TotalCreated,
        TotalApproved: stats.TotalApproved,
        TotalRejected: stats.TotalRejected,
        ByModerator:   mapModeratorStats(stats.ByModerator),
    }, nil
}

func mapModeratorStats(stats []domain.ModeratorStat) []contract.ModeratorStat {
    result := make([]contract.ModeratorStat, 0, len(stats))
    for i := range stats {
        result = append(result, contract.ModeratorStat{
            ModeratorID:   stats[i].ModeratorID,
            TotalApproved: stats[i].TotalApproved,
            TotalRejected: stats[i].TotalRejected,
        })
    }

    return result
}
