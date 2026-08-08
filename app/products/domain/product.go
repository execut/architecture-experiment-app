package domain

import (
    "errors"
    "strings"

    "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
    versiondomain "architecture-bricks/pkg/optimistic-locking/value-objects/domain"
)

var (
    ErrProductAlreadyExists  = errors.New("product already exists")
    ErrProductNotFound       = errors.New("product not found")
    ErrProductNameNotChanged = errors.New("product name has not changed")
    ErrProductAlreadyChanged  = errors.New("product already changed by other request")
    ErrProductAlreadyApproved = errors.New("product already approved")
    ErrProductAlreadyRejected = errors.New("product already rejected")
    ErrProductAlreadyDeleted  = errors.New("product already deleted")
    ErrProductNotDeleted      = errors.New("product not deleted")
    ErrProductAlreadyBlocked  = errors.New("product already blocked")
    ErrProductNotBlocked      = errors.New("product not blocked")
    ErrProductPriceRequired   = errors.New("product price is required")
    ErrProductQuantityRequired = errors.New("product quantity is required")
    ErrSelfModeration         = errors.New("cannot moderate own product")
    ErrProductCannotBeApproved = errors.New("product cannot be approved")
)

const (
    autoApprovableCat = "Кот"
    autoApprovableDog = "Собака"
)

var forbiddenKeywords = []string{"бесплатно", "гарантия 100%"}

type Product struct {
    id              ProductID
    userID          UserID
    name            Name
    category        Category
    price           Price
    quantity        Quantity
    lowStockThreshold LowStockThreshold
    description     Description
    status          ProductStatus
    approveReason   ApproveReason
    rejectionReason RejectionReason
    version         versiondomain.Version
    createdAt       string
    updatedAt       string
    idempotencyKey  string
    events          []domain.Event
}

var _ domain.Entity = (*Product)(nil)

func NewProduct(id ProductID) *Product {
    return &Product{
        id:      id,
        status:  ProductStatusPending,
        version: versiondomain.NewInitialVersion(),
    }
}

func (p *Product) Create(name Name, userID UserID, category Category, price Price, quantity Quantity, lowStockThreshold LowStockThreshold, description Description) {
    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductCreated{Name: name, UserID: userID, Category: category, Price: price, Quantity: quantity, LowStockThreshold: lowStockThreshold, Description: description}))
}

func (p *Product) UpdateName(name Name) error {
    if p.name == name {
        return ErrProductNameNotChanged
    }

    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductUpdated{Name: name}))

    return nil
}

func (p *Product) UpdatePrice(price Price) {
    if priceJumpOver30Percent(p.price.Value(), price.Value()) {
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
    }

    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductPriceChanged{Price: price}))
}

func priceJumpOver30Percent(oldPrice, newPrice uint64) bool {
    if oldPrice == 0 {
        return newPrice > 0
    }

    if newPrice > oldPrice {
        return float64(newPrice-oldPrice)/float64(oldPrice) > 0.3
    }

    return float64(oldPrice-newPrice)/float64(oldPrice) > 0.3
}

func (p *Product) UpdateCategory(category Category) {
    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductCategoryChanged{Category: category}))
}

func (p *Product) UpdateDescription(description Description) {
    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductDescriptionChanged{Description: description}))
}

func (p *Product) UpdateQuantity(quantity Quantity) {
    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductQuantityChanged{Quantity: quantity}))
}

func (p *Product) Approve(moderatorID ModeratorID, reason ApproveReason) error {
    if p.userID.String() == moderatorID.String() {
        return ErrSelfModeration
    }

    if p.rejectionReason == RejectionReasonAuto {
        return ErrProductCannotBeApproved
    }

    if p.status != ProductStatusPending {
        return ErrProductAlreadyApproved
    }

    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductApproved{Name: p.name, ModeratorID: moderatorID, Reason: reason}))

    return nil
}

func (p *Product) ShouldAutoApprove() bool {
    if p.price.Value() > 5000 {
        return false
    }

    switch p.name.String() {
    case autoApprovableCat, autoApprovableDog:
        return true
    default:
        return false
    }
}

func (p *Product) HasForbiddenKeyword() bool {
    desc := strings.ToLower(p.description.String())
    for _, keyword := range forbiddenKeywords {
        if strings.Contains(desc, strings.ToLower(keyword)) {
            return true
        }
    }

    return false
}

func (p *Product) AutoReject() {
    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductRejected{Name: p.name, Reason: RejectionReasonAuto}))
}

func (p *Product) AutoApprove(reason ApproveReason) {
    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductAutoApproved{Name: p.name, Reason: reason}))
}

func (p *Product) Reject(moderatorID ModeratorID, reason RejectionReason) error {
    if p.status == ProductStatusRejected {
        return ErrProductAlreadyRejected
    }

    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductRejected{Name: p.name, ModeratorID: moderatorID, Reason: reason}))

    return nil
}

func (p *Product) Delete(reason string) error {
    if p.status == ProductStatusBlocked {
        return ErrProductAlreadyBlocked
    }

    if p.status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }

    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductDeleted{Reason: reason}))

    return nil
}

func (p *Product) Restore() error {
    if p.status != ProductStatusDeleted {
        return ErrProductNotDeleted
    }

    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductRestored{}))

    return nil
}

func (p *Product) Block(reason string) error {
    if p.status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }

    if p.status == ProductStatusBlocked {
        return ErrProductAlreadyBlocked
    }

    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductBlocked{Reason: reason}))

    return nil
}

func (p *Product) Unblock() error {
    if p.status != ProductStatusBlocked {
        return ErrProductNotBlocked
    }

    p.AddAndApplyEvent(domain.NewEvent(p.version.Next(), ProductUnblocked{}))

    return nil
}

func (p *Product) ValidatePriceQuantity() error {
    if p.price.Value() == 0 {
        return ErrProductPriceRequired
    }

    if p.quantity.Value() == 0 {
        return ErrProductQuantityRequired
    }

    return nil
}

func (p *Product) AddAndApplyEvent(event domain.Event) {
    switch payload := event.Payload().(type) {
    case ProductCreated:
        p.name = payload.Name
        p.userID = payload.UserID
        p.category = payload.Category
        p.price = payload.Price
        p.quantity = payload.Quantity
        p.lowStockThreshold = payload.LowStockThreshold
        p.description = payload.Description
        p.version = event.Version()
    case ProductUpdated:
        p.name = payload.Name
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
        p.version = event.Version()
    case ProductPriceChanged:
        p.price = payload.Price
        p.version = event.Version()
    case ProductCategoryChanged:
        p.category = payload.Category
        p.version = event.Version()
    case ProductDescriptionChanged:
        p.description = payload.Description
        p.version = event.Version()
    case ProductQuantityChanged:
        p.quantity = payload.Quantity
        p.version = event.Version()
    case ProductApproved:
        p.status = ProductStatusApproved
        p.approveReason = payload.Reason
        p.version = event.Version()
    case ProductAutoApproved:
        p.name = payload.Name
        p.status = ProductStatusApproved
        p.approveReason = payload.Reason
        p.version = event.Version()
    case ProductRejected:
        p.status = ProductStatusRejected
        p.rejectionReason = payload.Reason
        p.version = event.Version()
    case ProductDeleted:
        p.status = ProductStatusDeleted
        p.version = event.Version()
    case ProductRestored:
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
        p.version = event.Version()
    case ProductBlocked:
        p.status = ProductStatusBlocked
        p.version = event.Version()
    case ProductUnblocked:
        p.status = ProductStatusPending
        p.version = event.Version()
    }

    p.events = append(p.events, event)
}

func (p *Product) EventList() []domain.Event {
    return p.events
}

func (p *Product) CleanEventList() {
    p.events = nil
}

func (p *Product) ID() ProductID {
    return p.id
}

func (p *Product) Name() Name {
    return p.name
}

func (p *Product) UserID() UserID {
    return p.userID
}

func (p *Product) Category() Category {
    return p.category
}

func (p *Product) Price() Price {
    return p.price
}

func (p *Product) Quantity() Quantity {
    return p.quantity
}

func (p *Product) LowStockThreshold() LowStockThreshold {
    return p.lowStockThreshold
}

func (p *Product) Description() Description {
    return p.description
}

func (p *Product) Status() ProductStatus {
    return p.status
}

func (p *Product) ApproveReason() ApproveReason {
    return p.approveReason
}

func (p *Product) RejectionReason() RejectionReason {
    return p.rejectionReason
}

func (p *Product) Version() versiondomain.Version {
    return p.version
}

func (p *Product) SetTimestamps(createdAt, updatedAt string) {
    p.createdAt = createdAt
    p.updatedAt = updatedAt
}

func (p *Product) SetIdempotencyKey(key string) {
    p.idempotencyKey = key
}

func (p *Product) IdempotencyKey() string {
    return p.idempotencyKey
}

func (p *Product) CreatedAt() string {
    return p.createdAt
}

func (p *Product) UpdatedAt() string {
    return p.updatedAt
}
