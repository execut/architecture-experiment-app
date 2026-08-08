package products

import (
    "context"
    "errors"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    "github.com/jackc/pgx/v5/pgxpool"
)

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
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    userID, err := domain.NewUserID(params.UserID)
    if err != nil {
        return contract.ErrInvalidUserID
    }

    name, err := domain.NewName(params.Name)
    if err != nil {
        return s.mapErr(err)
    }

    category, err := domain.NewCategory(params.Category)
    if err != nil {
        return err
    }

    price, err := domain.NewPrice(params.Price)
    if err != nil {
        return s.mapErr(err)
    }

    quantity, err := domain.NewQuantity(params.Quantity)
    if err != nil {
        return err
    }

    lowStockThreshold, err := domain.NewLowStockThreshold(params.LowStockThreshold)
    if err != nil {
        return err
    }

    description, err := domain.NewDescription(params.Description)
    if err != nil {
        return err
    }

    product := domain.NewProduct(productID)
    product.Create(name, userID, category, price, quantity, lowStockThreshold, description)
    product.SetIdempotencyKey(params.IdempotencyKey)

    if params.RequirePriceQuantity {
        if err := product.ValidatePriceQuantity(); err != nil {
            return s.mapErr(err)
        }
    }

    if product.ShouldAutoApprove() {
        product.AutoApprove(domain.ApproveReasonAuto)
    } else if product.HasForbiddenKeyword() {
        product.AutoReject()
    }

    if err := s.repository.Save(ctx, product); err != nil {
        if errors.Is(err, domain.ErrProductAlreadyExists) && params.IdempotencyKey != "" {
            existing, loadErr := s.repository.Load(ctx, productID)
            if loadErr == nil && existing.IdempotencyKey() == params.IdempotencyKey {
                return nil
            }
        }

        return s.mapErr(err)
    }

    return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := domain.NewUserID(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    name, err := domain.NewName(params.Name)
    if err != nil {
        return s.mapErr(err)
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapErr(err)
    }

    changed := false
    if product.Name().String() != name.String() {
        product.UpdateName(name)
        changed = true
    }

    if params.NewCategory != nil {
        category, err := domain.NewCategory(*params.NewCategory)
        if err != nil {
            return s.mapErr(err)
        }
        product.UpdateCategory(category)
        changed = true
    }

    if params.NewPrice != nil {
        price, err := domain.NewPrice(*params.NewPrice)
        if err != nil {
            return s.mapErr(err)
        }
        product.UpdatePrice(price)
        changed = true
    }

    if params.NewQuantity != nil {
        quantity, err := domain.NewQuantity(*params.NewQuantity)
        if err != nil {
            return s.mapErr(err)
        }
        product.UpdateQuantity(quantity)
        changed = true
    }

    if params.NewDescription != nil {
        description, err := domain.NewDescription(*params.NewDescription)
        if err != nil {
            return s.mapErr(err)
        }
        product.UpdateDescription(description)
        changed = true
    }

    if product.HasForbiddenKeyword() {
        product.AutoReject()
        changed = true
    }

    if !changed {
        return contract.ErrProductNameNotChanged
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapErr(err)
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := domain.NewUserID(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    price, err := domain.NewPrice(params.Price)
    if err != nil {
        return s.mapErr(err)
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapErr(err)
    }

    product.UpdatePrice(price)

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapErr(err)
    }

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := domain.NewUserID(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    quantity, err := domain.NewQuantity(params.Quantity)
    if err != nil {
        return err
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapErr(err)
    }

    product.UpdateQuantity(quantity)

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapErr(err)
    }

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := domain.NewModeratorID(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapErr(err)
    }

    moderatorID, err := domain.NewModeratorID(params.ModeratorID)
    if err != nil {
        return contract.ErrInvalidUserID
    }

    reason := domain.ApproveReasonModerator
    if params.Reason != "" {
        reason = domain.ApproveReason(params.Reason)
    }

    if err := product.Approve(moderatorID, reason); err != nil {
        return s.mapErr(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapErr(err)
    }

    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := domain.NewModeratorID(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapErr(err)
    }

    moderatorID, err := domain.NewModeratorID(params.ModeratorID)
    if err != nil {
        return contract.ErrInvalidUserID
    }

    reason := domain.RejectionReasonModerator
    if params.Reason != "" {
        isRepeat := s.isRepeatRejection(ctx, productID)
        if isRepeat && len([]rune(params.Reason)) < 50 {
            return contract.ErrSecondRejectReasonTooShort
        }
        if !isRepeat && len([]rune(params.Reason)) < 10 {
            return contract.ErrRejectReasonTooShort
        }
        reason = domain.RejectionReason(params.Reason)
    }

    if err := product.Reject(moderatorID, reason); err != nil {
        return s.mapErr(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapErr(err)
    }

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := domain.NewUserID(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapErr(err)
    }

    if err := product.Delete(params.Reason); err != nil {
        return s.mapErr(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapErr(err)
    }

    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := domain.NewUserID(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapErr(err)
    }

    if err := product.Restore(); err != nil {
        return s.mapErr(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapErr(err)
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := domain.NewModeratorID(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapErr(err)
    }

    if err := product.Block(params.Reason); err != nil {
        return s.mapErr(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapErr(err)
    }

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := domain.NewModeratorID(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return s.mapErr(err)
    }

    if err := product.Unblock(); err != nil {
        return s.mapErr(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return s.mapErr(err)
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.Product{}, contract.ErrInvalidProductID
    }

    product, err := s.repository.Load(ctx, productID)
    if err != nil {
        return contract.Product{}, s.mapErr(err)
    }

    result := contract.Product{
        ID:              product.ID().String(),
        Name:            product.Name().String(),
        UserID:          product.UserID().String(),
        Category:        product.Category().String(),
        Price:            product.Price().Value(),
        Quantity:         product.Quantity().Value(),
        LowStockThreshold: product.LowStockThreshold().Value(),
        Description:       product.Description().String(),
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

func (s *Service) isRepeatRejection(ctx context.Context, productID domain.ProductID) bool {
    records, err := s.repository.History(ctx, productID, "", "", "")
    if err != nil {
        return false
    }

    for _, record := range records {
        if record.Event == "product_rejected" {
            return true
        }
    }

    return false
}

func (s *Service) mapErr(err error) error {
    switch {
    case errors.Is(err, domain.ErrProductAlreadyExists):
        return contract.ErrProductAlreadyExists
    case errors.Is(err, domain.ErrProductNotFound):
        return contract.ErrProductNotFound
    case errors.Is(err, domain.ErrProductNameNotChanged):
        return contract.ErrProductNameNotChanged
    case errors.Is(err, domain.ErrProductNameRequired):
        return contract.ErrProductNameRequired
    case errors.Is(err, domain.ErrProductNameTooLong):
        return contract.ErrProductNameTooLong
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
    case errors.Is(err, domain.ErrProductAlreadyBlocked):
        return contract.ErrProductBlocked
    case errors.Is(err, domain.ErrProductNotBlocked):
        return contract.ErrProductNotBlocked
    case errors.Is(err, domain.ErrProductPriceRequired):
        return contract.ErrProductPriceRequired
    case errors.Is(err, domain.ErrProductQuantityRequired):
        return contract.ErrProductQuantityRequired
    case errors.Is(err, domain.ErrProductPriceExceeded):
        return contract.ErrProductPriceExceeded
    case errors.Is(err, domain.ErrSelfModeration):
        return contract.ErrSelfModeration
    case errors.Is(err, domain.ErrProductCannotBeApproved):
        return contract.ErrProductCannotBeApproved
    default:
        return err
    }
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    filter := domain.ListFilter{
        Status: domain.ProductStatusPending,
        Page:   params.Page,
        Limit:  params.Limit,
    }
    products, err := s.repository.List(ctx, filter)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, contract.Product{
            ID:              product.ID().String(),
            Name:            product.Name().String(),
            UserID:          product.UserID().String(),
            Category:        product.Category().String(),
            Price:           product.Price().Value(),
            Quantity:        product.Quantity().Value(),
            LowStockThreshold: product.LowStockThreshold().Value(),
            Description:       product.Description().String(),
            Status:          contract.ProductStatus(product.Status()),
            ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
            RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
        })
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
        result = append(result, contract.Product{
            ID:              product.ID().String(),
            Name:            product.Name().String(),
            UserID:          product.UserID().String(),
            Category:        product.Category().String(),
            Price:           product.Price().Value(),
            Quantity:        product.Quantity().Value(),
            LowStockThreshold: product.LowStockThreshold().Value(),
            Description:       product.Description().String(),
            Status:          contract.ProductStatus(product.Status()),
            ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
            RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
        })
    }

    return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    filter := domain.ListFilter{
        Status:    domain.ProductStatus(params.Status),
        Category:  params.Category,
        PriceFrom: params.PriceFrom,
        PriceTo:   params.PriceTo,
        SortBy:    params.SortBy,
        SortOrder: params.SortOrder,
        CreatedFrom: params.CreatedFrom,
        CreatedTo:   params.CreatedTo,
    }
    products, err := s.repository.List(ctx, filter)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, contract.Product{
            ID:              product.ID().String(),
            Name:            product.Name().String(),
            UserID:          product.UserID().String(),
            Category:        product.Category().String(),
            Price:           product.Price().Value(),
            Quantity:        product.Quantity().Value(),
            LowStockThreshold: product.LowStockThreshold().Value(),
            Description:       product.Description().String(),
            Status:          contract.ProductStatus(product.Status()),
            ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
            RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
        })
    }

    return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    products, err := s.repository.Search(ctx, params.Query, params.SearchIn)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, contract.Product{
            ID:              product.ID().String(),
            Name:            product.Name().String(),
            UserID:          product.UserID().String(),
            Category:        product.Category().String(),
            Price:           product.Price().Value(),
            Quantity:        product.Quantity().Value(),
            LowStockThreshold: product.LowStockThreshold().Value(),
            Description:       product.Description().String(),
            Status:          contract.ProductStatus(product.Status()),
            ApproveReason:   contract.ProductApproveReason(product.ApproveReason()),
            RejectionReason: contract.ProductRejectionReason(product.RejectionReason()),
        })
    }

    return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return nil, contract.ErrInvalidProductID
    }

    records, err := s.repository.History(ctx, productID, string(params.EventType), params.DateFrom, params.DateTo)
    if err != nil {
        return nil, err
    }

    rows := make([]contract.ProductHistoryRow, 0, len(records))
    for _, record := range records {
        id := record.ID
        if record.Event == "product_quantity_changed" || record.Event == "product_price_changed" {
            id = ""
        }

        rows = append(rows, contract.ProductHistoryRow{
            ID:              id,
            Event:           contract.ProductEvent(record.Event),
            ModeratorID:     record.ModeratorID.String(),
            Name:            record.Name.String(),
            ApproveReason:   contract.ProductApproveReason(record.ApproveReason),
            RejectionReason: contract.ProductRejectionReason(record.RejectionReason),
            Price:           record.Price.Value(),
            Quantity:        record.Quantity.Value(),
            Reason:          record.Reason,
        })
    }

    return rows, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    stats, err := s.repository.ModerationStats(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    result := contract.ModerationStats{
        PeriodStart:   stats.PeriodStart,
        PeriodEnd:     stats.PeriodEnd,
        TotalCreated:  stats.TotalCreated,
        TotalApproved: stats.TotalApproved,
        TotalRejected: stats.TotalRejected,
        ByModerator:   make([]contract.ModeratorStat, 0, len(stats.ByModerator)),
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
