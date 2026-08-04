package products

import (
    "context"
    "errors"
    "fmt"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    "github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    pool       *pgxpool.Pool
    repository domain.Repository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, fmt.Errorf("create connection pool: %w", err)
    }

    if err := pool.Ping(ctx); err != nil {
        pool.Close()

        return nil, fmt.Errorf("ping database: %w", err)
    }

    return &Service{
        pool:       pool,
        repository: newProductRepository(pool),
    }, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return mapDomainError(err)
    }

    userID, err := domain.NewUserID(params.UserID)
    if err != nil {
        return mapDomainError(err)
    }

    name, err := domain.NewProductName(params.Name)
    if err != nil {
        return mapDomainError(err)
    }

    category, err := domain.NewProductCategory(params.Category)
    if err != nil {
        return mapDomainError(err)
    }

    price, err := domain.NewPrice(params.Price)
    if err != nil {
        return mapDomainError(err)
    }

    quantity, err := domain.NewQuantity(params.Quantity)
    if err != nil {
        return mapDomainError(err)
    }

    lowStockThreshold, err := domain.NewLowStockThreshold(params.LowStockThreshold)
    if err != nil {
        return mapDomainError(err)
    }

    product := domain.NewProduct(productID)
    if err := product.Create(userID, name, category, price, quantity, lowStockThreshold, params.RequirePriceQuantity); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Create(ctx, product); err != nil {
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
    case errors.Is(err, domain.ErrProductNotBlocked):
        return contract.ErrProductNotBlocked
    case errors.Is(err, domain.ErrProductPriceRequired):
        return contract.ErrProductPriceRequired
    case errors.Is(err, domain.ErrProductQuantityRequired):
        return contract.ErrProductQuantityRequired
    case errors.Is(err, domain.ErrProductNameTooLong):
        return contract.ErrProductNameTooLong
    case errors.Is(err, domain.ErrProductNameInvalidChars):
        return contract.ErrProductNameInvalidChars
    default:
        return err
    }
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return mapDomainError(err)
    }

    name, err := domain.NewProductName(params.Name)
    if err != nil {
        return mapDomainError(err)
    }

    product := domain.NewProduct(productID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Rename(name); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return mapDomainError(err)
    }

    price, err := domain.NewPrice(params.Price)
    if err != nil {
        return mapDomainError(err)
    }

    product := domain.NewProduct(productID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.UpdatePrice(price); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return mapDomainError(err)
    }

    quantity, err := domain.NewQuantity(params.Quantity)
    if err != nil {
        return mapDomainError(err)
    }

    product := domain.NewProduct(productID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.UpdateQuantity(quantity); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return mapDomainError(err)
    }

    moderatorID, err := domain.NewModeratorID(params.ModeratorID)
    if err != nil {
        return mapDomainError(err)
    }

    reason := params.Reason
    if reason == "" {
        reason = string(contract.ProductApproveReasonModerator)
    }

    approveReason, err := domain.NewApproveReason(reason)
    if err != nil {
        return mapDomainError(err)
    }

    product := domain.NewProduct(productID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Approve(moderatorID, approveReason); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return mapDomainError(err)
    }

    moderatorID, err := domain.NewModeratorID(params.ModeratorID)
    if err != nil {
        return mapDomainError(err)
    }

    reason := params.Reason
    if reason == "" {
        reason = string(contract.ProductRejectionReasonModerator)
    }

    rejectionReason, err := domain.NewRejectionReason(reason)
    if err != nil {
        return mapDomainError(err)
    }

    product := domain.NewProduct(productID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Reject(moderatorID, rejectionReason); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return mapDomainError(err)
    }

    product := domain.NewProduct(productID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Delete(); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return mapDomainError(err)
    }

    product := domain.NewProduct(productID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Restore(); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return mapDomainError(err)
    }

    moderatorID, err := domain.NewModeratorID(params.ModeratorID)
    if err != nil {
        return mapDomainError(err)
    }

    product := domain.NewProduct(productID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Block(moderatorID); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return mapDomainError(err)
    }

    product := domain.NewProduct(productID)
    if err := s.repository.Load(ctx, product); err != nil {
        return mapDomainError(err)
    }

    if err := product.Unblock(); err != nil {
        return mapDomainError(err)
    }

    if err := s.repository.Save(ctx, product); err != nil {
        return mapDomainError(err)
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return contract.Product{}, mapDomainError(err)
    }

    product := domain.NewProduct(productID)
    if err := s.repository.Load(ctx, product); err != nil {
        return contract.Product{}, mapDomainError(err)
    }

    return toContractProduct(product), nil
}

func toContractProduct(product *domain.Product) contract.Product {
    return contract.Product{
        ID:              product.ID().String(),
        Name:            product.Name().Value(),
        UserID:          product.UserID().String(),
        Status:          contract.ProductStatus(product.Status().String()),
        ApproveReason:   contract.ProductApproveReason(product.ApproveReason().Value()),
        RejectionReason: contract.ProductRejectionReason(product.RejectionReason().Value()),
        Category:        product.Category().Value(),
        Price:           product.Price().Value(),
        Quantity:        product.Quantity().Value(),
        LowStockThreshold: product.LowStockThreshold().Value(),
    }
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    return s.listByStatus(ctx, domain.StatusPending)
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    return s.listByStatus(ctx, domain.StatusRejected)
}

func (s *Service) listByStatus(ctx context.Context, status domain.ProductStatus) ([]contract.Product, error) {
    products, err := s.repository.ListByStatus(ctx, status)
    if err != nil {
        return nil, mapDomainError(err)
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, toContractProduct(product))
    }

    return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    products, err := s.repository.List(ctx, domain.ListFilter{
        Status:    domain.ProductStatus(params.Status),
        Category:  params.Category,
        PriceFrom: params.PriceFrom,
        PriceTo:   params.PriceTo,
        SortBy:    params.SortBy,
        SortOrder: params.SortOrder,
    })
    if err != nil {
        return nil, mapDomainError(err)
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, toContractProduct(product))
    }

    return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    products, err := s.repository.Search(ctx, params.Query)
    if err != nil {
        return nil, mapDomainError(err)
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, toContractProduct(product))
    }

    return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    productID, err := domain.NewProductID(params.ProductID)
    if err != nil {
        return nil, mapDomainError(err)
    }

    history, err := s.repository.History(ctx, productID)
    if err != nil {
        return nil, mapDomainError(err)
    }

    result := make([]contract.ProductHistoryRow, 0, len(history))
    for _, row := range history {
        result = append(result, contract.ProductHistoryRow{
            ID:              row.ID,
            Event:           contract.ProductEvent(row.Event),
            Name:            row.Name,
            ApproveReason:   contract.ProductApproveReason(row.ApproveReason),
            RejectionReason: contract.ProductRejectionReason(row.RejectionReason),
            ModeratorID:     row.ModeratorID,
            Quantity:        row.Quantity,
            Price:           row.Price,
        })
    }

    return result, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    stats, err := s.repository.Statistics(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, mapDomainError(err)
    }

    return contract.ModerationStats{
        PeriodStart:   stats.PeriodStart,
        PeriodEnd:     stats.PeriodEnd,
        TotalCreated:  stats.TotalCreated,
        TotalApproved: stats.TotalApproved,
        TotalRejected: stats.TotalRejected,
    }, nil
}
