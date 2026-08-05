package domain

import (
    "errors"
    "strings"
    "time"

    "github.com/google/uuid"
)

var (
    ErrInvalidProductID      = errors.New("invalid product id")
    ErrInvalidUserID         = errors.New("invalid user id")
    ErrProductNameRequired   = errors.New("product name is required")
    ErrProductAlreadyExists  = errors.New("product already exists")
    ErrProductNotFound       = errors.New("product not found")
    ErrProductNameNotChanged = errors.New("product name has not changed")
    ErrProductAlreadyChanged = errors.New("product already changed by other request")
    ErrProductAlreadyApproved = errors.New("product already approved")
    ErrProductAlreadyRejected = errors.New("product already rejected")
    ErrProductAlreadyDeleted  = errors.New("product already deleted")
    ErrProductPriceRequired   = errors.New("product price is required")
    ErrProductQuantityRequired = errors.New("product quantity is required")
    ErrProductNameTooLong     = errors.New("product name too long")
    ErrProductPriceExceeded   = errors.New("product price exceeds maximum")
    ErrSelfModeration         = errors.New("cannot moderate own product")
    ErrRejectReasonRequired   = errors.New("reject reason is required")
    ErrRejectReasonTooShort   = errors.New("reject reason must be at least 10 characters")
    ErrProductNotDeleted      = errors.New("product not deleted")
    ErrProductBlocked         = errors.New("product blocked")
    ErrSecondRejectReasonTooShort = errors.New("reject reason must be at least 50 characters for repeated rejection")
    ErrProductCannotBeApproved = errors.New("product cannot be approved")
)

var blockedKeywords = []string{"бесплатно", "гарантия 100%"}

func HasBlockedKeyword(description string) bool {
    lower := strings.ToLower(description)
    for _, keyword := range blockedKeywords {
        if strings.Contains(lower, strings.ToLower(keyword)) {
            return true
        }
    }

    return false
}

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
    Category          string
    Price             uint64
    Quantity          uint64
    LowStockThreshold uint64
    Description       string
    Status            ProductStatus
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
    CreatedAt         time.Time
    UpdatedAt         time.Time
    IdempotencyKey    string
    Version           int
    events            []Event
}

func NewProduct(id, userID, name, category, description string, price, quantity, lowStockThreshold uint64, requirePriceQuantity bool, idempotencyKey string) (*Product, error) {
    if _, err := uuid.Parse(id); err != nil {
        return nil, ErrInvalidProductID
    }

    if _, err := uuid.Parse(userID); err != nil {
        return nil, ErrInvalidUserID
    }

    name = normalizeName(name)

    if name == "" {
        return nil, ErrProductNameRequired
    }

    if len(name) > 200 {
        return nil, ErrProductNameTooLong
    }

    if requirePriceQuantity && price == 0 {
        return nil, ErrProductPriceRequired
    }

    if requirePriceQuantity && quantity == 0 {
        return nil, ErrProductQuantityRequired
    }

    product := &Product{
        ID:                id,
        UserID:            userID,
        Name:              name,
        Category:          category,
        Price:             price,
        Quantity:          quantity,
        LowStockThreshold: lowStockThreshold,
        Description:       description,
        IdempotencyKey:    idempotencyKey,
        Status:            ProductStatusPending,
        Version:           1,
    }

    product.events = append(product.events, Event{
        ID:   uuid.NewString(),
        Type: EventProductCreated,
        Name: name,
    })

    if HasBlockedKeyword(description) {
        product.Status = ProductStatusRejected
        product.RejectionReason = ProductRejectionReasonAuto

        product.events = append(product.events, Event{
            ID:              uuid.NewString(),
            Type:            EventProductRejected,
            Name:            name,
            RejectionReason: ProductRejectionReasonAuto,
        })
    }

    return product, nil
}

func ShouldAutoApprove(name string, price uint64) bool {
    return (name == "Кот" || name == "Собака") && price <= 5000
}

func ValidateRejectReason(reason string) error {
    if reason == "" {
        return ErrRejectReasonRequired
    }

    if len(reason) < 10 {
        return ErrRejectReasonTooShort
    }

    return nil
}

func ValidateSecondRejectReason(reason string, previouslyRejected bool) error {
    if previouslyRejected && reason != "" && len(reason) < 50 {
        return ErrSecondRejectReasonTooShort
    }

    return nil
}

func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func (p *Product) Events() []Event {
    return p.events
}

func (p *Product) UpdatePrice(price uint64) error {
    if price > 10000000 {
        return ErrProductPriceExceeded
    }

    oldPrice := p.Price

    if price != oldPrice && (price*10 > oldPrice*13 || price*10 < oldPrice*7) {
        p.Status = ProductStatusPending
        p.ApproveReason = ""
        p.RejectionReason = ""
    }

    p.Price = price
    p.Version++

    p.events = append(p.events, Event{
        Type:  EventProductPriceChanged,
        Price: price,
    })

    return nil
}

func (p *Product) UpdateQuantity(quantity uint64) {
    p.Quantity = quantity
    p.Version++

    p.events = append(p.events, Event{
        Type:     EventProductQuantityChanged,
        Quantity: quantity,
    })
}
func (p *Product) UpdateDetails(newName string, newCategory *string, newPrice, newQuantity *uint64, newDescription *string) error {
    newName = normalizeName(newName)

    hasOptional := newCategory != nil || newPrice != nil || newQuantity != nil || newDescription != nil
    nameChanged := newName != p.Name

    if !nameChanged && !hasOptional {
        return ErrProductNameNotChanged
    }

    p.Name = newName

    if newCategory != nil {
        p.Category = *newCategory
    }

    if newPrice != nil {
        p.Price = *newPrice
    }

    if newQuantity != nil {
        p.Quantity = *newQuantity
    }

    if newDescription != nil {
        p.Description = *newDescription
    }

    p.Version++

    if nameChanged && (p.Status == ProductStatusApproved || p.Status == ProductStatusRejected) {
        p.Status = ProductStatusPending
        p.ApproveReason = ""
        p.RejectionReason = ""
    }

    p.events = append(p.events, Event{
        ID:   uuid.NewString(),
        Type: EventProductUpdated,
        Name: newName,
    })

    if HasBlockedKeyword(p.Description) {
        p.Status = ProductStatusRejected
        p.RejectionReason = ProductRejectionReasonAuto

        p.events = append(p.events, Event{
            ID:              uuid.NewString(),
            Type:            EventProductRejected,
            Name:            newName,
            RejectionReason: ProductRejectionReasonAuto,
        })
    }

    return nil
}

func (p *Product) Approve(reason ProductApproveReason, moderatorID string) error {
    if p.Status == ProductStatusApproved {
        return ErrProductAlreadyApproved
    }

    if p.RejectionReason == ProductRejectionReasonAuto {
        return ErrProductCannotBeApproved
    }

    if p.UserID == moderatorID {
        return ErrSelfModeration
    }

    p.Status = ProductStatusApproved
    p.ApproveReason = reason
    p.Version++

    eventType := EventProductApproved
    if reason == ProductApproveReasonAuto {
        eventType = EventProductAutoApproved
    }

    p.events = append(p.events, Event{
        ID:            uuid.NewString(),
        Type:          eventType,
        Name:          p.Name,
        ApproveReason: reason,
        ModeratorID:   moderatorID,
    })

    return nil
}

func (p *Product) Delete(reason string) error {
    if p.Status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }

    if p.Status == ProductStatusBlocked {
        return ErrProductBlocked
    }

    p.Status = ProductStatusDeleted
    p.Version++

    p.events = append(p.events, Event{
        ID:     uuid.NewString(),
        Type:   EventProductDeleted,
        Reason: reason,
    })

    return nil
}

func (p *Product) Restore() {
    p.Status = ProductStatusPending
    p.Version++
}

func (p *Product) Block(reason string) error {
    if p.Status == ProductStatusDeleted {
        return ErrProductNotDeleted
    }

    p.Status = ProductStatusBlocked
    p.Version++

    p.events = append(p.events, Event{
        ID:     uuid.NewString(),
        Type:   EventProductBlocked,
        Reason: reason,
    })

    return nil
}

func (p *Product) Unblock() {
    p.Status = ProductStatusPending
    p.Version++
}

func (p *Product) Reject(reason ProductRejectionReason, moderatorID string) error {
    if p.Status == ProductStatusRejected {
        return ErrProductAlreadyRejected
    }

    p.Status = ProductStatusRejected
    p.RejectionReason = reason
    p.Version++

    p.events = append(p.events, Event{
        ID:              uuid.NewString(),
        Type:            EventProductRejected,
        Name:            p.Name,
        RejectionReason: reason,
        ModeratorID:     moderatorID,
    })

    return nil
}
