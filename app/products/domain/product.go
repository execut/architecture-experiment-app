package domain

import (
    "math"
    "strings"

    pkgdomain "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
    pkgversion "architecture-bricks/pkg/optimistic-locking/value-objects/domain"
)

var _ pkgdomain.Entity = (*Product)(nil)

type Product struct {
    id              ProductID
    userID          UserID
    name            ProductName
    category        ProductCategory
    price           ProductPrice
    quantity        ProductQuantity
    description     ProductDescription
    status          ProductStatus
    approveReason   ProductApproveReason
    rejectionReason ProductRejectionReason
    createdAt       string
    updatedAt       string
    version         pkgversion.Version
    events          []pkgdomain.Event
}

func NewProduct(id ProductID) *Product {
    return &Product{
        id:      id,
        status:  ProductStatusPending,
        version: pkgversion.NewInitialVersion(),
        events:  []pkgdomain.Event{},
    }
}

func (p *Product) Create(userID UserID, name ProductName, category ProductCategory, price ProductPrice, quantity ProductQuantity, description ProductDescription, requirePriceQuantity bool, idempotencyKey string) error {
    if requirePriceQuantity {
        if price.Value() == 0 {
            return ErrProductPriceRequired
        }
        if quantity.Value() == 0 {
            return ErrProductQuantityRequired
        }
    }
    if price.Value() > maxProductPrice {
        return ErrProductPriceExceeded
    }

    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductCreated{
        ID:             p.id,
        UserID:         userID,
        Name:           name,
        Category:       category,
        Price:          price,
        Quantity:       quantity,
        Description:    description,
        IdempotencyKey: idempotencyKey,
    }))

    if isAutoApprovable(name) && price.Value() <= maxAutoApprovePrice {
        p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductAutoApproved{
            ID:            p.id,
            Name:          name,
            ApproveReason: ProductApproveReasonAuto,
        }))
    }

    if containsForbiddenKeyword(description) {
        p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductRejected{
            ID:              p.id,
            Name:            name,
            RejectionReason: ProductRejectionReasonAuto,
        }))
    }

    return nil
}

func containsForbiddenKeyword(description ProductDescription) bool {
    lower := strings.ToLower(description.Value())
    return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

func isAutoApprovable(name ProductName) bool {
    switch name.Value() {
    case "Кот", "Собака":
        return true
    }

    return false
}

func (p *Product) Update(name ProductName, category ProductCategory, price ProductPrice, quantity ProductQuantity, description ProductDescription) error {
    if price.Value() > maxProductPrice {
        return ErrProductPriceExceeded
    }
    if p.name == name && p.category == category && p.price == price && p.quantity == quantity && p.description == description {
        return ErrProductNameNotChanged
    }

    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductUpdated{
        ID:          p.id,
        Name:        name,
        Category:    category,
        Price:       price,
        Quantity:    quantity,
        Description: description,
    }))

    if containsForbiddenKeyword(description) {
        p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductRejected{
            ID:              p.id,
            Name:            name,
            RejectionReason: ProductRejectionReasonAuto,
        }))
    }

    return nil
}

func (p *Product) Approve(moderatorID string, reason ProductApproveReason) error {
    if p.status == ProductStatusRejected && p.rejectionReason == ProductRejectionReasonAuto {
        return ErrProductCannotBeApproved
    }
    if moderatorID == p.userID.String() {
        return ErrSelfModeration
    }
    if p.status == ProductStatusApproved {
        return ErrProductAlreadyApproved
    }

    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductApproved{
        ID:            p.id,
        ModeratorID:   moderatorID,
        Name:          p.name,
        ApproveReason: reason,
    }))

    return nil
}

func (p *Product) Reject(moderatorID string, reason ProductRejectionReason) error {
    if p.status == ProductStatusRejected {
        return ErrProductAlreadyRejected
    }

    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductRejected{
        ID:              p.id,
        ModeratorID:     moderatorID,
        Name:            p.name,
        RejectionReason: reason,
    }))

    return nil
}

func (p *Product) Delete(reason string) error {
    if p.status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }
    if p.status == ProductStatusBlocked {
        return ErrProductBlocked
    }

    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductDeleted{
        ID:     p.id,
        Reason: reason,
    }))

    return nil
}

func (p *Product) Restore() error {
    if p.status != ProductStatusDeleted {
        return ErrProductNotDeleted
    }

    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductRestored{
        ID: p.id,
    }))

    return nil
}

func (p *Product) UpdatePrice(price ProductPrice) error {
    if price.Value() > maxProductPrice {
        return ErrProductPriceExceeded
    }

    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductPriceChanged{
        ID:              p.id,
        Price:           price,
        ResetModeration: p.isPriceJump(price),
    }))

    return nil
}

func (p *Product) isPriceJump(newPrice ProductPrice) bool {
    if p.price.Value() == 0 {
        return false
    }

    change := math.Abs(float64(newPrice.Value()) - float64(p.price.Value()))
    return change/float64(p.price.Value()) > 0.30
}

func (p *Product) UpdateQuantity(quantity ProductQuantity) {
    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductQuantityChanged{
        ID:       p.id,
        Quantity: quantity,
    }))
}

func (p *Product) Block(reason string) error {
    if p.status == ProductStatusDeleted {
        return ErrProductNotDeleted
    }

    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductBlocked{
        ID:     p.id,
        Reason: reason,
    }))

    return nil
}

func (p *Product) Unblock() {
    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductUnblocked{
        ID: p.id,
    }))
}

func (p *Product) AddAndApplyEvent(event pkgdomain.Event) {
    p.events = append(p.events, event)

    switch pl := event.Payload().(type) {
    case ProductCreated:
        p.userID = pl.UserID
        p.name = pl.Name
        p.category = pl.Category
        p.price = pl.Price
        p.quantity = pl.Quantity
        p.description = pl.Description
        p.version = event.Version()
    case ProductUpdated:
        p.name = pl.Name
        p.category = pl.Category
        p.price = pl.Price
        p.quantity = pl.Quantity
        p.description = pl.Description
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
        p.version = event.Version()
    case ProductApproved:
        p.status = ProductStatusApproved
        p.approveReason = pl.ApproveReason
        p.version = event.Version()
    case ProductRejected:
        p.status = ProductStatusRejected
        p.rejectionReason = pl.RejectionReason
        p.version = event.Version()
    case ProductAutoApproved:
        p.status = ProductStatusApproved
        p.approveReason = pl.ApproveReason
        p.version = event.Version()
    case ProductDeleted:
        p.status = ProductStatusDeleted
        p.version = event.Version()
    case ProductRestored:
        p.status = ProductStatusPending
        p.version = event.Version()
    case ProductPriceChanged:
        p.price = pl.Price
        if pl.ResetModeration {
            p.status = ProductStatusPending
            p.approveReason = ""
            p.rejectionReason = ""
        }
        p.version = event.Version()
    case ProductQuantityChanged:
        p.quantity = pl.Quantity
        p.version = event.Version()
    case ProductBlocked:
        p.status = ProductStatusBlocked
        p.version = event.Version()
    case ProductUnblocked:
        p.status = ProductStatusPending
        p.version = event.Version()
    }
}

func (p *Product) EventList() []pkgdomain.Event {
    return p.events
}

func (p *Product) CleanEventList() {
    p.events = nil
}

func (p *Product) ID() ProductID {
    return p.id
}

func (p *Product) UserID() UserID {
    return p.userID
}

func (p *Product) Name() ProductName {
    return p.name
}

func (p *Product) Category() ProductCategory {
    return p.category
}

func (p *Product) Price() ProductPrice {
    return p.price
}

func (p *Product) Quantity() ProductQuantity {
    return p.quantity
}

func (p *Product) Description() ProductDescription {
    return p.description
}

func (p *Product) SetTimestamps(createdAt, updatedAt string) {
    p.createdAt = createdAt
    p.updatedAt = updatedAt
}

func (p *Product) CreatedAt() string {
    return p.createdAt
}

func (p *Product) UpdatedAt() string {
    return p.updatedAt
}

func (p *Product) Version() pkgversion.Version {
    return p.version
}

func (p *Product) Status() ProductStatus {
    return p.status
}

func (p *Product) ApproveReason() ProductApproveReason {
    return p.approveReason
}

func (p *Product) RejectionReason() ProductRejectionReason {
    return p.rejectionReason
}
