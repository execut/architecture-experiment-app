package products

import (
    "context"
    "strings"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

const maxProductPrice = uint64(10_000_000)

type Service struct {
    productRepository *ProductRepository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    if err := pool.Ping(ctx); err != nil {
        pool.Close()

        return nil, err
    }

    return &Service{
        productRepository: NewProductRepository(pool),
    }, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    userID, err := uuid.Parse(params.UserID)
    if err != nil {
        return contract.ErrInvalidUserID
    }

    pendingCount, err := s.productRepository.CountPendingByUser(ctx, userID)
    if err != nil {
        return err
    }
    if pendingCount >= 4 {
        return contract.ErrTooManyPendingProducts
    }

    name := normalizeName(params.Name)
    if name == "" {
        return contract.ErrProductNameRequired
    }

    if len([]rune(name)) > 200 {
        return contract.ErrProductNameTooLong
    }

    if params.RequirePriceQuantity {
        if params.Price == 0 {
            return contract.ErrProductPriceRequired
        }
        if params.Quantity == 0 {
            return contract.ErrProductQuantityRequired
        }
    }

    autoApprove := (name == "Кот" || name == "Собака") && params.Price <= 5000
    autoReject := containsFraudKeyword(params.Description)
    if autoReject {
        autoApprove = false
    }

    return s.productRepository.Create(ctx, productID, userID, name, params.Category, params.Price, params.Quantity, params.Description, params.IdempotencyKey, autoApprove, autoReject)
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    name := normalizeName(params.Name)
    if name == "" {
        return contract.ErrProductNameRequired
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, productID)
    if err != nil {
        return err
    }

    hasOtherChanges := params.NewCategory != nil || params.NewPrice != nil || params.NewQuantity != nil || params.NewDescription != nil

    if product.Name == name && !hasOtherChanges {
        return contract.ErrProductNameNotChanged
    }

    resetModeration := product.Status == contract.ProductStatusApproved || product.Status == contract.ProductStatusRejected

    newDescription := product.Description
    if params.NewDescription != nil {
        newDescription = *params.NewDescription
    }
    autoReject := containsFraudKeyword(newDescription)
    if autoReject {
        resetModeration = false
    }

    return s.productRepository.Update(ctx, productID, name, params.NewCategory, params.NewPrice, params.NewQuantity, params.NewDescription, version, resetModeration, autoReject)
}

func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func containsFraudKeyword(description string) bool {
    lower := strings.ToLower(description)

    return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    if params.Price > maxProductPrice {
        return contract.ErrProductPriceExceeded
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, productID)
    if err != nil {
        return err
    }

    resetModeration := false
    if product.Price != 0 {
        var diff uint64
        if params.Price > product.Price {
            diff = params.Price - product.Price
        } else {
            diff = product.Price - params.Price
        }
        resetModeration = float64(diff)/float64(product.Price) > 0.30
    }

    return s.productRepository.UpdatePrice(ctx, productID, params.Price, version, resetModeration)
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    _, version, err := s.productRepository.GetWithVersion(ctx, productID)
    if err != nil {
        return err
    }

    return s.productRepository.UpdateQuantity(ctx, productID, params.Quantity, version)
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    moderatorID, err := uuid.Parse(params.ModeratorID)
    if err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, productID)
    if err != nil {
        return err
    }

    if product.UserID == params.ModeratorID {
        return contract.ErrSelfModeration
    }

    if product.RejectionReason == contract.ProductRejectionReasonAuto {
        return contract.ErrProductCannotBeApproved
    }

    if product.Status == contract.ProductStatusApproved {
        return contract.ErrProductAlreadyApproved
    }

    reason := params.Reason
    if reason == "" {
        reason = string(contract.ProductApproveReasonModerator)
    }

    return s.productRepository.Approve(ctx, productID, moderatorID, product.Name, reason, version)
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    moderatorID, err := uuid.Parse(params.ModeratorID)
    if err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, productID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusRejected {
        return contract.ErrProductAlreadyRejected
    }

    previousRejects, err := s.productRepository.ProductHistory(ctx, productID, contract.EventProductRejected, "", "")
    if err != nil {
        return err
    }

    reason := params.Reason
    if reason == "" {
        reason = string(contract.ProductRejectionReasonModerator)
    } else if len(previousRejects) > 0 {
        if len([]rune(reason)) < 50 {
            return contract.ErrSecondRejectReasonTooShort
        }
    } else if len([]rune(reason)) < 10 {
        return contract.ErrRejectReasonTooShort
    }

    return s.productRepository.Reject(ctx, productID, moderatorID, product.Name, reason, version)
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, productID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    if product.Status == contract.ProductStatusBlocked {
        return contract.ErrProductBlocked
    }

    return s.productRepository.Delete(ctx, productID, product.Name, params.Reason, version)
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, productID)
    if err != nil {
        return err
    }

    return s.productRepository.Restore(ctx, productID, product.Name, version)
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, productID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    return s.productRepository.Block(ctx, productID, product.Name, params.Reason, version)
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, productID)
    if err != nil {
        return err
    }

    return s.productRepository.Unblock(ctx, productID, product.Name, version)
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return contract.Product{}, contract.ErrInvalidProductID
    }

    if params.IncludeTimestamps {
        return s.productRepository.GetWithTimestamps(ctx, productID)
    }

    return s.productRepository.Get(ctx, productID)
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    return s.productRepository.ListPending(ctx, params.Page, params.Limit)
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    return s.productRepository.ListRejected(ctx)
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    return s.productRepository.List(ctx, string(params.Status), params.Category, params.PriceFrom, params.PriceTo, params.CreatedFrom, params.CreatedTo, params.SortBy, params.SortOrder)
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    return s.productRepository.Search(ctx, params.Query, params.SearchIn)
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    productID, err := uuid.Parse(params.ProductID)
    if err != nil {
        return nil, contract.ErrInvalidProductID
    }

    return s.productRepository.ProductHistory(ctx, productID, params.EventType, params.DateFrom, params.DateTo)
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    return s.productRepository.ModerationStats(ctx, params.DateFrom, params.DateTo)
}
