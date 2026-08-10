package products

import (
    "context"
    "strings"

    "architecture-bricks/contract"

    "github.com/google/uuid"
)

var _ contract.Application = (*Service)(nil)

type ProductRepository interface {
    Create(
        ctx context.Context,
        productID, userID, name, category, description, idempotencyKey string,
        price, quantity uint64,
        version int,
        status contract.ProductStatus,
        approveReason contract.ProductApproveReason,
        rejectionReason contract.ProductRejectionReason,
    ) error
    Get(ctx context.Context, productID string) (contract.Product, int, error)
    UpdateName(
        ctx context.Context,
        productID, newName string,
        version int,
        newStatus contract.ProductStatus,
        newCategory *string,
        newPrice *uint64,
        newDescription *string,
        rejectionReason *contract.ProductRejectionReason,
    ) error
    UpdatePrice(ctx context.Context, productID string, price uint64, version int, resetModeration bool) error
    UpdateQuantity(ctx context.Context, productID string, quantity uint64, version int) error
    Approve(ctx context.Context, productID string, version int, approveReason contract.ProductApproveReason) error
    Reject(ctx context.Context, productID string, version int, rejectionReason contract.ProductRejectionReason) error
    Delete(ctx context.Context, productID string, version int) error
    Restore(ctx context.Context, productID string, version int) error
    Block(ctx context.Context, productID string, version int) error
    Unblock(ctx context.Context, productID string, version int) error
    SaveEvent(ctx context.Context, entryID string, eventType contract.ProductEvent, payload map[string]any) error
    ListEvents(
        ctx context.Context,
        entryID string,
        eventType contract.ProductEvent,
        dateFrom, dateTo string,
    ) ([]contract.ProductHistoryRow, error)
    RejectionCount(ctx context.Context, productID string) (int, error)
    ListByStatus(ctx context.Context, status contract.ProductStatus) ([]contract.Product, error)
    ListByStatusPaginated(ctx context.Context, status contract.ProductStatus, page, limit uint64) ([]contract.Product, error)
    ListByCategory(ctx context.Context, category string) ([]contract.Product, error)
    ListByPriceRange(ctx context.Context, from, to uint64) ([]contract.Product, error)
    ListByCreatedRange(ctx context.Context, from, to string) ([]contract.Product, error)
    ListByPriceSort(ctx context.Context, order string) ([]contract.Product, error)
    ListByCreatedAtSort(ctx context.Context, order string) ([]contract.Product, error)
    SearchByName(ctx context.Context, query string) ([]contract.Product, error)
    SearchInDescription(ctx context.Context, query string) ([]contract.Product, error)
    ModerationStatistics(ctx context.Context, dateFrom, dateTo string) (contract.ModerationStats, error)
}

type Service struct {
    productRepository ProductRepository
}

type ServiceOption func(*Service)

func WithProductRepository(repository ProductRepository) ServiceOption {
    return func(s *Service) {
        s.productRepository = repository
    }
}

func NewService(ctx context.Context, databaseURL string, options ...ServiceOption) (*Service, error) {
    service := &Service{}

    for _, option := range options {
        option(service)
    }

    if service.productRepository == nil {
        productRepository, err := newProductRepository(ctx, databaseURL)
        if err != nil {
            return nil, err
        }

        service.productRepository = productRepository
    }

    return service, nil
}

const maxProductPrice uint64 = 10_000_000

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    name := normalizeName(params.Name)
    if name == "" {
        return contract.ErrProductNameRequired
    }

    if len(name) > 200 {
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

    if params.Price > maxProductPrice {
        return contract.ErrProductPriceExceeded
    }

    status := contract.ProductStatusPending
    approveReason := contract.ProductApproveReason("")
    rejectionReason := contract.ProductRejectionReason("")

    if hasFraudKeyword(params.Description) {
        status = contract.ProductStatusRejected
        rejectionReason = contract.ProductRejectionReasonAuto
    } else if (name == "Кот" || name == "Собака") && params.Price <= 5000 {
        status = contract.ProductStatusApproved
        approveReason = contract.ProductApproveReasonAuto
    }

    if err := s.productRepository.Create(ctx, params.ProductID, params.UserID, name, params.Category, params.Description, params.IdempotencyKey, params.Price, params.Quantity, 1, status, approveReason, rejectionReason); err != nil {
        return err
    }

    if err := s.productRepository.SaveEvent(ctx, params.ProductID, contract.EventProductCreated,
        map[string]any{"name": name}); err != nil {
        return err
    }

    if status == contract.ProductStatusApproved {
        return s.productRepository.SaveEvent(ctx, params.ProductID, contract.EventProductAutoApproved,
            map[string]any{"name": name, "approve_reason": string(contract.ProductApproveReasonAuto)})
    }

    return nil
}

func hasFraudKeyword(description string) bool {
    lower := strings.ToLower(description)
    return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    name := normalizeName(params.Name)
    if name == "" {
        return contract.ErrProductNameRequired
    }

    if len(name) > 200 {
        return contract.ErrProductNameTooLong
    }

    if params.NewPrice != nil && *params.NewPrice > maxProductPrice {
        return contract.ErrProductPriceExceeded
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Name == name && params.NewCategory == nil && params.NewPrice == nil && params.NewDescription == nil {
        return contract.ErrProductNameNotChanged
    }

    newStatus := product.Status
    if product.Status == contract.ProductStatusApproved || product.Status == contract.ProductStatusRejected {
        newStatus = contract.ProductStatusPending
    }

    effectiveDescription := product.Description
    if params.NewDescription != nil {
        effectiveDescription = *params.NewDescription
    }

    var rejectionReason *contract.ProductRejectionReason
    if hasFraudKeyword(effectiveDescription) {
        newStatus = contract.ProductStatusRejected
        auto := contract.ProductRejectionReasonAuto
        rejectionReason = &auto
    }

    if err := s.productRepository.UpdateName(ctx, params.ProductID, name, version, newStatus,
        params.NewCategory, params.NewPrice, params.NewDescription, rejectionReason); err != nil {
        return err
    }

    return s.productRepository.SaveEvent(ctx, params.ProductID, contract.EventProductUpdated,
        map[string]any{"name": name})
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    if params.Price > maxProductPrice {
        return contract.ErrProductPriceExceeded
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    resetModeration := false
    if product.Price > 0 {
        diff := float64(params.Price) - float64(product.Price)
        if diff < 0 {
            diff = -diff
        }

        if diff/float64(product.Price) > 0.3 {
            resetModeration = true
        }
    }

    if err := s.productRepository.UpdatePrice(ctx, params.ProductID, params.Price, version, resetModeration); err != nil {
        return err
    }

    return s.productRepository.SaveEvent(ctx, params.ProductID, contract.EventProductPriceChanged,
        map[string]any{"price": params.Price})
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    _, version, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if err := s.productRepository.UpdateQuantity(ctx, params.ProductID, params.Quantity, version); err != nil {
        return err
    }

    return s.productRepository.SaveEvent(ctx, params.ProductID, contract.EventProductQuantityChanged,
        map[string]any{"quantity": params.Quantity})
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID)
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

    approveReason := contract.ProductApproveReasonModerator
    if params.Reason != "" {
        approveReason = contract.ProductApproveReason(params.Reason)
    }

    if err := s.productRepository.Approve(ctx, params.ProductID, version, approveReason); err != nil {
        return err
    }

    return s.productRepository.SaveEvent(ctx, params.ProductID, contract.EventProductApproved,
        map[string]any{
            "name":           product.Name,
            "moderator_id":   params.ModeratorID,
            "approve_reason": string(approveReason),
        })
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.UserID == params.ModeratorID {
        return contract.ErrSelfModeration
    }

    if product.Status == contract.ProductStatusRejected {
        return contract.ErrProductAlreadyRejected
    }

    if params.Reason != "" {
        rejectionCount, err := s.productRepository.RejectionCount(ctx, params.ProductID)
        if err != nil {
            return err
        }

        if rejectionCount > 0 && len(params.Reason) < 50 {
            return contract.ErrSecondRejectReasonTooShort
        }

        if rejectionCount == 0 && len(params.Reason) < 10 {
            return contract.ErrRejectReasonTooShort
        }
    }

    rejectionReason := contract.ProductRejectionReasonModerator
    if params.Reason != "" {
        rejectionReason = contract.ProductRejectionReason(params.Reason)
    }

    if err := s.productRepository.Reject(ctx, params.ProductID, version, rejectionReason); err != nil {
        return err
    }

    return s.productRepository.SaveEvent(ctx, params.ProductID, contract.EventProductRejected,
        map[string]any{
            "name":             product.Name,
            "moderator_id":     params.ModeratorID,
            "rejection_reason": string(rejectionReason),
        })
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    if product.Status == contract.ProductStatusBlocked {
        return contract.ErrProductBlocked
    }

    if err := s.productRepository.Delete(ctx, params.ProductID, version); err != nil {
        return err
    }

    return s.productRepository.SaveEvent(ctx, params.ProductID, contract.EventProductDeleted,
        map[string]any{"reason": params.Reason})
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    _, version, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    return s.productRepository.Restore(ctx, params.ProductID, version)
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    if err := s.productRepository.Block(ctx, params.ProductID, version); err != nil {
        return err
    }

    return s.productRepository.SaveEvent(ctx, params.ProductID, contract.EventProductBlocked,
        map[string]any{"reason": params.Reason})
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    _, version, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    return s.productRepository.Unblock(ctx, params.ProductID, version)
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.Product{}, contract.ErrInvalidProductID
    }

    product, _, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return contract.Product{}, err
    }

    if !params.IncludeTimestamps {
        product.CreatedAt = ""
        product.UpdatedAt = ""
    }

    return product, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    if params.Limit > 0 {
        return s.productRepository.ListByStatusPaginated(ctx, contract.ProductStatusPending, params.Page, params.Limit)
    }

    return s.productRepository.ListByStatus(ctx, contract.ProductStatusPending)
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    return s.productRepository.ListByStatus(ctx, contract.ProductStatusRejected)
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    if params.Category != "" {
        return s.productRepository.ListByCategory(ctx, params.Category)
    }

    if params.PriceFrom != 0 || params.PriceTo != 0 {
        return s.productRepository.ListByPriceRange(ctx, params.PriceFrom, params.PriceTo)
    }

    if params.CreatedFrom != "" || params.CreatedTo != "" {
        return s.productRepository.ListByCreatedRange(ctx, params.CreatedFrom, params.CreatedTo)
    }

    if params.SortBy == "price" {
        return s.productRepository.ListByPriceSort(ctx, params.SortOrder)
    }

    if params.SortBy == "created_at" {
        return s.productRepository.ListByCreatedAtSort(ctx, params.SortOrder)
    }

    return s.productRepository.ListByStatus(ctx, params.Status)
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    if params.SearchIn == "description" {
        return s.productRepository.SearchInDescription(ctx, params.Query)
    }

    return s.productRepository.SearchByName(ctx, params.Query)
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    return s.productRepository.ListEvents(ctx, params.ProductID, params.EventType, params.DateFrom, params.DateTo)
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    return s.productRepository.ModerationStatistics(ctx, params.DateFrom, params.DateTo)
}
