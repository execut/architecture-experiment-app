package domain

import (
    "math"
    "strings"

    "github.com/google/uuid"
)

type ProductStatus string

const (
    ProductStatusPending  ProductStatus = "pending"
    ProductStatusApproved ProductStatus = "approved"
    ProductStatusRejected ProductStatus = "rejected"
    ProductStatusDeleted  ProductStatus = "deleted"
    ProductStatusBlocked  ProductStatus = "blocked"
)

type ProductApproveReason string

const (
    ProductApproveReasonModerator ProductApproveReason = "Moderator"
    ProductApproveReasonAuto      ProductApproveReason = "Auto"
)

type ProductRejectionReason string

const (
    ProductRejectionReasonModerator ProductRejectionReason = "Moderator"
    ProductRejectionReasonAuto      ProductRejectionReason = "Auto"
)

type Product struct {
    ID              string
    UserID          string
    Name            string
    Category        string
    Price           uint64
    Quantity        uint64
    LowStockThreshold uint64
    Description     string
    CreatedAt       string
    UpdatedAt       string
    IdempotencyKey  string
    Status          ProductStatus
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
    Version         int
}

const maxProductNameLength = 200
const maxProductPrice = 10000000
const minRejectReasonLength = 10
const minSecondRejectReasonLength = 50
const maxAutoApprovePrice = 5000

func NewProduct(id string, userID string, name string, categories ...string) (*Product, error) {
    if err := uuid.Validate(id); err != nil {
        return nil, ErrInvalidProductID
    }

    if err := uuid.Validate(userID); err != nil {
        return nil, ErrInvalidUserID
    }

    name = normalizeName(name)
    if name == "" {
        return nil, ErrProductNameRequired
    }

    if len(name) > maxProductNameLength {
        return nil, ErrProductNameTooLong
    }

    category := ""
    if len(categories) > 0 {
        category = categories[0]
    }

    return &Product{
        ID:      id,
        UserID:  userID,
        Name:    name,
        Category: category,
        Status:  ProductStatusPending,
        Version: 1,
    }, nil
}

func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func (p *Product) SetPrice(price uint64) {
    p.Price = price
}

func (p *Product) SetQuantity(quantity uint64) {
    p.Quantity = quantity
}

func (p *Product) SetLowStockThreshold(threshold uint64) {
    p.LowStockThreshold = threshold
}

func (p *Product) SetDescription(description string) {
    p.Description = description
}

func (p *Product) SetCategory(category string) {
    p.Category = category
}

func (p *Product) SetIdempotencyKey(key string) {
    p.IdempotencyKey = key
}

func (p *Product) EnsurePriceQuantity(require bool) error {
    if !require {
        return nil
    }

    if p.Price == 0 {
        return ErrProductPriceRequired
    }

    if p.Quantity == 0 {
        return ErrProductQuantityRequired
    }

    return nil
}

func (p *Product) ValidatePriceLimit() error {
    if p.Price > maxProductPrice {
        return ErrProductPriceExceeded
    }

    return nil
}

func (p *Product) MaybeReturnToModeration(oldPrice uint64) {
    if p.Price == oldPrice || oldPrice == 0 {
        return
    }

    change := math.Abs(float64(p.Price) - float64(oldPrice))
    if change/float64(oldPrice) > 0.30 {
        p.Status = ProductStatusPending
        p.ApproveReason = ""
        p.RejectionReason = ""
    }
}

func (p *Product) IsLowStock() bool {
    return p.LowStockThreshold > 0 && p.Quantity < p.LowStockThreshold
}

func (p *Product) UpdateName(name string) error {
    name = normalizeName(name)
    if name == "" {
        return ErrProductNameRequired
    }

    if len(name) > maxProductNameLength {
        return ErrProductNameTooLong
    }

    if name == p.Name {
        return ErrProductNameNotChanged
    }

    p.Name = name
    p.Status = ProductStatusPending
    p.ApproveReason = ""
    p.RejectionReason = ""
    p.Version++

    return nil
}

func (p *Product) Approve(moderatorID string, reason string) error {
    if p.Status == ProductStatusApproved {
        return ErrProductAlreadyApproved
    }

    if p.RejectionReason == ProductRejectionReasonAuto {
        return ErrProductCannotBeApproved
    }

    if moderatorID == p.UserID {
        return ErrSelfModeration
    }

    if reason == "" {
        reason = string(ProductApproveReasonModerator)
    }

    p.Status = ProductStatusApproved
    p.ApproveReason = ProductApproveReason(reason)
    p.Version++

    return nil
}

func (p *Product) Reject(reason string, isRepeat bool) error {
    if p.Status == ProductStatusRejected {
        return ErrProductAlreadyRejected
    }

    if reason == "" {
        reason = string(ProductRejectionReasonModerator)
    } else {
        minLength := minRejectReasonLength
        if isRepeat {
            minLength = minSecondRejectReasonLength
        }

        if len(reason) < minLength {
            if isRepeat {
                return ErrSecondRejectReasonTooShort
            }

            return ErrRejectReasonTooShort
        }
    }

    p.Status = ProductStatusRejected
    p.RejectionReason = ProductRejectionReason(reason)
    p.Version++

    return nil
}

func (p *Product) ShouldAutoReject() bool {
    description := strings.ToLower(p.Description)

    return strings.Contains(description, "бесплатно") || strings.Contains(description, "гарантия 100%")
}

func (p *Product) AutoReject() error {
    p.Status = ProductStatusRejected
    p.RejectionReason = ProductRejectionReasonAuto
    p.Version++

    return nil
}

func (p *Product) ShouldAutoApprove() bool {
    if p.Name != "Кот" && p.Name != "Собака" {
        return false
    }

    return p.Price <= maxAutoApprovePrice
}

func (p *Product) AutoApprove() error {
    p.Status = ProductStatusApproved
    p.ApproveReason = ProductApproveReasonAuto
    p.Version++

    return nil
}

func (p *Product) Delete() error {
    if p.Status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }

    if p.Status == ProductStatusBlocked {
        return ErrProductBlocked
    }

    p.Status = ProductStatusDeleted
    p.Version++

    return nil
}

func (p *Product) Restore() error {
    p.Status = ProductStatusPending
    p.Version++

    return nil
}

func (p *Product) Block() error {
    if p.Status == ProductStatusDeleted {
        return ErrProductNotDeleted
    }

    p.Status = ProductStatusBlocked
    p.Version++

    return nil
}

func (p *Product) Unblock() error {
    p.Status = ProductStatusPending
    p.Version++

    return nil
}
