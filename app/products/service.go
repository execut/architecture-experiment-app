package products

import (
    "context"
    "errors"
    "strings"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    productRepository ProductRepository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{
        productRepository: NewPostgresProductRepository(pool),
    }, nil
}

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

    if params.IdempotencyKey != "" {
        _, err := s.productRepository.FindByIdempotencyKey(ctx, params.IdempotencyKey)
        if err == nil {
            return nil
        }
        if !errors.Is(err, contract.ErrProductNotFound) {
            return err
        }
    }

    err := s.productRepository.Create(ctx, contract.Product{
        ID:            params.ProductID,
        Name:          name,
        UserID:        params.UserID,
        Category:      params.Category,
        Price:         params.Price,
        Quantity:      params.Quantity,
        Description:   params.Description,
        IdempotencyKey: params.IdempotencyKey,
        Status:        contract.ProductStatusPending,
    })
    if err != nil {
        return err
    }

    err = s.productRepository.AddEvent(ctx, params.ProductID, contract.ProductEventRecord{
        Type:    contract.EventProductCreated,
        Payload: contract.ProductEventPayload{Name: name},
    })
    if err != nil {
        return err
    }

    if containsFraudKeyword(params.Description) {
        _, version, err := s.productRepository.GetWithVersion(ctx, params.ProductID)
        if err != nil {
            return err
        }

        err = s.productRepository.Reject(ctx, params.ProductID, version, contract.ProductRejectionReasonAuto)
        if err != nil {
            return err
        }

        return s.productRepository.AddEvent(ctx, params.ProductID, contract.ProductEventRecord{
            Type: contract.EventProductRejected,
            Payload: contract.ProductEventPayload{
                Name:            name,
                RejectionReason: contract.ProductRejectionReasonAuto,
            },
        })
    }

    if (name == "Кот" || name == "Собака") && params.Price <= 5000 {
        _, version, err := s.productRepository.GetWithVersion(ctx, params.ProductID)
        if err != nil {
            return err
        }

        err = s.productRepository.Approve(ctx, params.ProductID, version, contract.ProductApproveReasonAuto)
        if err != nil {
            return err
        }

        err = s.productRepository.AddEvent(ctx, params.ProductID, contract.ProductEventRecord{
            Type:    contract.EventProductAutoApproved,
            Payload: contract.ProductEventPayload{Name: name, ApproveReason: contract.ProductApproveReasonAuto},
        })
        if err != nil {
            return err
        }
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.Product{}, contract.ErrInvalidProductID
    }

    return s.productRepository.Get(ctx, params.ProductID, params.IncludeTimestamps)
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    name := normalizeName(params.Name)

    product, version, err := s.productRepository.GetWithVersion(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Name == name && params.NewCategory == nil && params.NewPrice == nil &&
        params.NewQuantity == nil && params.NewDescription == nil {
        return contract.ErrProductNameNotChanged
    }

    newStatus := product.Status
    if product.Status == contract.ProductStatusApproved || product.Status == contract.ProductStatusRejected {
        newStatus = contract.ProductStatusPending
    }

    if params.NewDescription != nil && containsFraudKeyword(*params.NewDescription) {
        newStatus = contract.ProductStatusRejected
    }

    err = s.productRepository.Update(ctx, params.ProductID, version, contract.ProductUpdate{
        Name:        name,
        NewStatus:   newStatus,
        Category:    params.NewCategory,
        Price:       params.NewPrice,
        Quantity:    params.NewQuantity,
        Description: params.NewDescription,
    })
    if err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.ProductEventRecord{
        Type:    contract.EventProductUpdated,
        Payload: contract.ProductEventPayload{Name: name},
    })
}

func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func containsFraudKeyword(description string) bool {
    d := strings.ToLower(description)
    return strings.Contains(d, "бесплатно") || strings.Contains(d, "гарантия 100%")
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusApproved {
        return contract.ErrProductAlreadyApproved
    }

    if product.RejectionReason == contract.ProductRejectionReasonAuto {
        return contract.ErrProductCannotBeApproved
    }

    if product.UserID == params.ModeratorID {
        return contract.ErrSelfModeration
    }

    reason := contract.ProductApproveReason(params.Reason)
    if reason == "" {
        reason = contract.ProductApproveReasonModerator
    }

    err = s.productRepository.Approve(ctx, params.ProductID, version, reason)
    if err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.ProductEventRecord{
        Type: contract.EventProductApproved,
        Payload: contract.ProductEventPayload{
            Name:          product.Name,
            ModeratorID:   params.ModeratorID,
            ApproveReason: reason,
        },
    })
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusRejected {
        return contract.ErrProductAlreadyRejected
    }

    if params.Reason != "" {
        wasRejected, err := s.productRepository.WasPreviouslyRejected(ctx, params.ProductID)
        if err != nil {
            return err
        }
        if wasRejected {
            if len(params.Reason) < 50 {
                return contract.ErrSecondRejectReasonTooShort
            }
        } else if len(params.Reason) < 10 {
            return contract.ErrRejectReasonTooShort
        }
    }

    reason := contract.ProductRejectionReason(params.Reason)
    if reason == "" {
        reason = contract.ProductRejectionReasonModerator
    }

    err = s.productRepository.Reject(ctx, params.ProductID, version, reason)
    if err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.ProductEventRecord{
        Type: contract.EventProductRejected,
        Payload: contract.ProductEventPayload{
            Name:            product.Name,
            ModeratorID:     params.ModeratorID,
            RejectionReason: reason,
        },
    })
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    return s.productRepository.History(ctx, params.ProductID, params.EventType, params.DateFrom, params.DateTo)
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    return s.productRepository.Pending(ctx, params.Page, params.Limit)
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    if params.Price > 10_000_000 {
        return contract.ErrProductPriceExceeded
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, params.ProductID)
    if err != nil {
        return err
    }

    newStatus := product.Status
    if priceChangeExceeds30(product.Price, params.Price) &&
        (product.Status == contract.ProductStatusApproved || product.Status == contract.ProductStatusRejected) {
        newStatus = contract.ProductStatusPending
    }

    err = s.productRepository.UpdatePrice(ctx, params.ProductID, version, params.Price, newStatus)
    if err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.ProductEventRecord{
        Type:    contract.EventProductPriceChanged,
        Payload: contract.ProductEventPayload{Price: params.Price},
    })
}

func priceChangeExceeds30(oldPrice uint64, newPrice uint64) bool {
    if oldPrice == 0 {
        return newPrice > 0
    }

    delta := int64(newPrice) - int64(oldPrice)
    if delta < 0 {
        delta = -delta
    }

    return delta*100 > 30*int64(oldPrice)
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    _, version, err := s.productRepository.GetWithVersion(ctx, params.ProductID)
    if err != nil {
        return err
    }

    err = s.productRepository.UpdateQuantity(ctx, params.ProductID, version, params.Quantity)
    if err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.ProductEventRecord{
        Type:    contract.EventProductQuantityChanged,
        Payload: contract.ProductEventPayload{Quantity: params.Quantity},
    })
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    if product.Status == contract.ProductStatusBlocked {
        return contract.ErrProductBlocked
    }

    err = s.productRepository.Delete(ctx, params.ProductID, version)
    if err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.ProductEventRecord{
        Type:    contract.EventProductDeleted,
        Payload: contract.ProductEventPayload{Reason: params.Reason},
    })
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Status != contract.ProductStatusDeleted {
        return contract.ErrProductNotDeleted
    }

    return s.productRepository.Restore(ctx, params.ProductID, version)
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    err = s.productRepository.Block(ctx, params.ProductID, version)
    if err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.ProductEventRecord{
        Type:    contract.EventProductBlocked,
        Payload: contract.ProductEventPayload{ModeratorID: params.ModeratorID, Reason: params.Reason},
    })
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.ModeratorID); err != nil {
        return contract.ErrInvalidUserID
    }

    product, version, err := s.productRepository.GetWithVersion(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Status != contract.ProductStatusBlocked {
        return contract.ErrProductNotBlocked
    }

    err = s.productRepository.Unblock(ctx, params.ProductID, version)
    if err != nil {
        return err
    }

    return s.productRepository.AddEvent(ctx, params.ProductID, contract.ProductEventRecord{
        Type:    contract.EventProductUnblocked,
        Payload: contract.ProductEventPayload{ModeratorID: params.ModeratorID},
    })
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    return s.productRepository.Rejected(ctx)
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    return s.productRepository.List(ctx, params)
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    return s.productRepository.Search(ctx, params.Query, params.SearchIn)
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    return s.productRepository.Stats(ctx, params.DateFrom, params.DateTo)
}
