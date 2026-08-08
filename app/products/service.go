package products

import (
    "context"
    "strings"
    "unicode"

    "architecture-bricks/contract"

    "github.com/google/uuid"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    productRepository *ProductRepository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    productRepository, err := NewProductRepository(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{productRepository: productRepository}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    params.Name = normalizeName(params.Name)

    if params.Name == "" {
        return contract.ErrProductNameRequired
    }

    if len(params.Name) > 200 {
        return contract.ErrProductNameTooLong
    }

    if !hasValidNameChars(params.Name) {
        return contract.ErrProductNameInvalidChars
    }

    if params.RequirePriceQuantity && params.Price == 0 {
        return contract.ErrProductPriceRequired
    }

    if params.RequirePriceQuantity && params.Quantity == 0 {
        return contract.ErrProductQuantityRequired
    }

    if err := s.productRepository.Create(ctx, CreateParams{
        ProductID:      params.ProductID,
        UserID:         params.UserID,
        Name:           params.Name,
        Category:       params.Category,
        Price:          params.Price,
        Quantity:       params.Quantity,
        Description:    params.Description,
        IdempotencyKey: params.IdempotencyKey,
    }); err != nil {
        return err
    }

    if err := s.productRepository.AddEvent(ctx, params.ProductID, contract.EventProductCreated, map[string]interface{}{
        "name": params.Name,
    }); err != nil {
        return err
    }

    if (params.Name == "Кот" || params.Name == "Собака") && params.Price <= autoApproveMaxPrice {
        _, version, err := s.productRepository.Get(ctx, params.ProductID, false)
        if err != nil {
            return err
        }

        if err := s.productRepository.Approve(ctx, params.ProductID, version, contract.ProductStatusApproved, contract.ProductApproveReasonAuto); err != nil {
            return err
        }

        if err := s.productRepository.AddEvent(ctx, params.ProductID, contract.EventProductAutoApproved, map[string]interface{}{
            "name":           params.Name,
            "approve_reason": contract.ProductApproveReasonAuto,
        }); err != nil {
            return err
        }
    }

    if isFraudulentDescription(params.Description) {
        _, version, err := s.productRepository.Get(ctx, params.ProductID, false)
        if err != nil {
            return err
        }

        return s.productRepository.Reject(ctx, params.ProductID, version, contract.ProductStatusRejected, contract.ProductRejectionReasonAuto)
    }

    return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    params.Name = normalizeName(params.Name)

    product, version, err := s.productRepository.Get(ctx, params.ProductID, false)
    if err != nil {
        return err
    }

    nameChanged := product.Name != params.Name
    hasOtherChanges := params.NewCategory != nil || params.NewPrice != nil || params.NewQuantity != nil || params.NewDescription != nil

    if !nameChanged && !hasOtherChanges {
        return contract.ErrProductNameNotChanged
    }

    if err := s.productRepository.Update(ctx, UpdateParams{
        ProductID:      params.ProductID,
        Version:        version,
        Name:           params.Name,
        NewCategory:    params.NewCategory,
        NewPrice:       params.NewPrice,
        NewQuantity:    params.NewQuantity,
        NewDescription: params.NewDescription,
    }); err != nil {
        return err
    }

    if err := s.productRepository.AddEvent(ctx, params.ProductID, contract.EventProductUpdated, map[string]interface{}{
        "name": params.Name,
    }); err != nil {
        return err
    }

    description := product.Description
    if params.NewDescription != nil {
        description = *params.NewDescription
    }

    if isFraudulentDescription(description) {
        _, newVersion, err := s.productRepository.Get(ctx, params.ProductID, false)
        if err != nil {
            return err
        }

        return s.productRepository.Reject(ctx, params.ProductID, newVersion, contract.ProductStatusRejected, contract.ProductRejectionReasonAuto)
    }

    return nil
}

const maxProductPrice = 10_000_000
const autoApproveMaxPrice = 5_000

var fraudulentKeywords = []string{"бесплатно", "гарантия 100%"}

func isFraudulentDescription(description string) bool {
    lower := strings.ToLower(description)

    for _, keyword := range fraudulentKeywords {
        if strings.Contains(lower, keyword) {
            return true
        }
    }

    return false
}

func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func hasValidNameChars(name string) bool {
    for _, r := range name {
        if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' {
            continue
        }

        return false
    }

    return true
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if params.Price > maxProductPrice {
        return contract.ErrProductPriceExceeded
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID, false)
    if err != nil {
        return err
    }

    resetModeration := false
    if product.Price > 0 {
        change := params.Price - product.Price
        if product.Price > params.Price {
            change = product.Price - params.Price
        }

        if change > product.Price*30/100 {
            resetModeration = true
        }
    } else if params.Price > 0 {
        resetModeration = true
    }

    if err := s.productRepository.UpdatePrice(ctx, params.ProductID, params.Price, version, resetModeration); err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.EventProductPriceChanged, map[string]interface{}{
        "price": params.Price,
    })
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    _, version, err := s.productRepository.Get(ctx, params.ProductID, false)
    if err != nil {
        return err
    }

    if err := s.productRepository.UpdateQuantity(ctx, params.ProductID, params.Quantity, version); err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.EventProductQuantityChanged, map[string]interface{}{
        "quantity": params.Quantity,
    })
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    reason := contract.ProductApproveReasonModerator
    if params.Reason != "" {
        reason = contract.ProductApproveReason(params.Reason)
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID, false)
    if err != nil {
        return err
    }

    if product.UserID == params.ModeratorID {
        return contract.ErrSelfModeration
    }

    if product.Status == contract.ProductStatusApproved {
        return contract.ErrProductAlreadyApproved
    }

    if product.RejectionReason == contract.ProductRejectionReasonAuto {
        return contract.ErrProductCannotBeApproved
    }

    if err := s.productRepository.Approve(
        ctx,
        params.ProductID,
        version,
        contract.ProductStatusApproved,
        reason,
    ); err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.EventProductApproved, map[string]interface{}{
        "moderator_id":   params.ModeratorID,
        "name":           product.Name,
        "approve_reason": reason,
    })
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    reason := contract.ProductRejectionReasonModerator
    if params.Reason != "" {
        repeated, err := s.productRepository.HasRejectedEvent(ctx, params.ProductID)
        if err != nil {
            return err
        }

        if repeated {
            if len(params.Reason) < 50 {
                return contract.ErrSecondRejectReasonTooShort
            }
        } else if len(params.Reason) < 10 {
            return contract.ErrRejectReasonTooShort
        }

        reason = contract.ProductRejectionReason(params.Reason)
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID, false)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusRejected {
        return contract.ErrProductAlreadyRejected
    }

    if err := s.productRepository.Reject(
        ctx,
        params.ProductID,
        version,
        contract.ProductStatusRejected,
        reason,
    ); err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.EventProductRejected, map[string]interface{}{
        "moderator_id":     params.ModeratorID,
        "name":             product.Name,
        "rejection_reason": reason,
    })
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID, false)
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

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.EventProductDeleted, map[string]interface{}{
        "name":   product.Name,
        "reason": params.Reason,
    })
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID, false)
    if err != nil {
        return err
    }

    if err := s.productRepository.Restore(ctx, params.ProductID, version); err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.EventProductRestored, map[string]interface{}{
        "name": product.Name,
    })
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID, false)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    if err := s.productRepository.Block(ctx, params.ProductID, version); err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.EventProductBlocked, map[string]interface{}{
        "moderator_id": params.ModeratorID,
        "name":         product.Name,
        "reason":       params.Reason,
    })
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, version, err := s.productRepository.Get(ctx, params.ProductID, false)
    if err != nil {
        return err
    }

    if err := s.productRepository.Unblock(ctx, params.ProductID, version); err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.EventProductUnblocked, map[string]interface{}{
        "moderator_id": params.ModeratorID,
        "name":         product.Name,
    })
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    product, _, err := s.productRepository.Get(ctx, params.ProductID, params.IncludeTimestamps)

    return product, err
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    return s.productRepository.Pending(ctx, params.Page, params.Limit)
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    return s.productRepository.Rejected(ctx)
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    return s.productRepository.List(ctx, params.Status, params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    return s.productRepository.Search(ctx, params.Query, params.SearchIn)
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    return s.productRepository.History(ctx, params.ProductID, params.EventType, params.DateFrom, params.DateTo)
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    return s.productRepository.ModerationStatistics(ctx, params.DateFrom, params.DateTo)
}
