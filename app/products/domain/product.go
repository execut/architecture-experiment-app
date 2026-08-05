package domain

import (
	"strings"

	eventdomain "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
	versiondomain "architecture-bricks/pkg/optimistic-locking/value-objects/domain"
)

const maxAutoApprovePrice = uint64(5000)

var forbiddenKeywords = []string{"бесплатно", "гарантия 100%"}

var _ eventdomain.Entity = (*Product)(nil)

// Product — агрегат товара.
type Product struct {
    id              ProductID
    userID          UserID
    name            ProductName
    category        ProductCategory
    price           Price
    quantity        Quantity
	lowStockThreshold LowStockThreshold
	description       Description
	status            ProductStatus
	createdAt         string
	updatedAt         string
	approveReason     ApproveReason
    rejectionReason RejectionReason
    version         versiondomain.Version
    events          []eventdomain.Event
}

func NewProduct(id ProductID) *Product {
    return &Product{
        id:      id,
        version: versiondomain.NewInitialVersion(),
    }
}

func (p *Product) Create(userID UserID, name ProductName, category ProductCategory, price Price, quantity Quantity, lowStockThreshold LowStockThreshold, requirePriceQuantity bool, description Description) error {
    if requirePriceQuantity {
        if price.Value() == 0 {
            return ErrProductPriceRequired
        }
        if quantity.Value() == 0 {
            return ErrProductQuantityRequired
        }
    }

    p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductCreated{
        ProductID:         p.id,
        UserID:            userID,
        Name:              name,
        Category:          category,
        Price:             price,
        Quantity:          quantity,
        LowStockThreshold: lowStockThreshold,
        Description:       description,
    }))

	if isAutoApprovable(name) && price.Value() <= maxAutoApprovePrice {
		p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductAutoApproved{
			Name:          name,
			ApproveReason: NewAutoApproveReason(),
		}))
	}

	if containsForbiddenKeyword(description.Value()) {
		p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductAutoRejected{
			RejectionReason: NewAutoRejectionReason(),
		}))
	}

	return nil
}

func isAutoApprovable(name ProductName) bool {
	return name.Value() == "Кот" || name.Value() == "Собака"
}

func priceChangeExceeds30Percent(oldPrice, newPrice Price) bool {
	if oldPrice.Value() == 0 {
		return false
	}

	change := float64(newPrice.Value()) - float64(oldPrice.Value())
	if change < 0 {
		change = -change
	}

	return change/float64(oldPrice.Value()) > 0.30
}

func containsForbiddenKeyword(description string) bool {
	lower := strings.ToLower(description)
	for _, keyword := range forbiddenKeywords {
		if strings.Contains(lower, keyword) {
			return true
		}
	}

	return false
}

func (p *Product) Rename(name ProductName) error {
    if p.name == name {
        return ErrProductNameNotChanged
    }

    p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductUpdated{
        Name: name,
    }))

    return nil
}

func (p *Product) Approve(moderatorID ModeratorID, reason ApproveReason) error {
	if p.status == StatusApproved {
		return ErrProductAlreadyApproved
	}

	if p.rejectionReason.Value() == "Auto" {
		return ErrProductCannotBeApproved
	}

	if moderatorID.String() == p.userID.String() {
		return ErrSelfModeration
	}

	p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductApproved{
		Name:          p.name,
		ModeratorID:   moderatorID,
		ApproveReason: reason,
	}))

	return nil
}

func (p *Product) Reject(moderatorID ModeratorID, reason RejectionReason) error {
    if p.status == StatusRejected {
        return ErrProductAlreadyRejected
    }

    p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductRejected{
        Name:            p.name,
        ModeratorID:     moderatorID,
        RejectionReason: reason,
    }))

    return nil
}

func (p *Product) Delete(reason string) error {
	if p.status == StatusDeleted {
		return ErrProductAlreadyDeleted
	}

	if p.status == StatusBlocked {
		return ErrProductBlocked
	}

	p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductDeleted{
		Reason: reason,
	}))

	return nil
}

func (p *Product) Restore() error {
    if p.status != StatusDeleted {
        return ErrProductNotDeleted
    }

    p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductRestored{}))

    return nil
}

func (p *Product) UpdatePrice(price Price) error {
    p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductPriceChanged{
        Price: price,
    }))

    return nil
}

func (p *Product) UpdateQuantity(quantity Quantity) error {
    p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductQuantityChanged{
        Quantity: quantity,
    }))

    return nil
}

func (p *Product) UpdateInfo(name ProductName, category *ProductCategory, price *Price, quantity *Quantity, description *Description) error {
	changed := false

	if p.name != name {
		p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductUpdated{
			Name: name,
		}))
		changed = true
	}

	if category != nil && *category != p.category {
		p.category = *category
		p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductCategoryChanged{
			Category: *category,
		}))
		changed = true
	}

	if price != nil && *price != p.price {
		p.price = *price
		p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductPriceChanged{
			Price: *price,
		}))
		changed = true
	}

	if quantity != nil && *quantity != p.quantity {
		p.quantity = *quantity
		p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductQuantityChanged{
			Quantity: *quantity,
		}))
		changed = true
	}

	if description != nil && *description != p.description {
		p.description = *description
		p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductDescriptionChanged{
			Description: *description,
		}))

		if containsForbiddenKeyword(description.Value()) {
			p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductAutoRejected{
				RejectionReason: NewAutoRejectionReason(),
			}))
		}

		changed = true
	}

	if !changed {
		return ErrProductNameNotChanged
	}

	return nil
}

func (p *Product) Block(moderatorID ModeratorID, reason string) error {
	if p.status == StatusDeleted {
		return ErrProductDeleted
	}

	p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductBlocked{
		ModeratorID: moderatorID,
		Reason:      reason,
	}))

	return nil
}

func (p *Product) Unblock() error {
    if p.status != StatusBlocked {
        return ErrProductNotBlocked
    }

    p.AddAndApplyEvent(eventdomain.NewEvent(p.version.Next(), ProductUnblocked{}))

    return nil
}

func (p *Product) EventList() []eventdomain.Event {
    return p.events
}

func (p *Product) AddAndApplyEvent(event eventdomain.Event) {
    switch payload := event.Payload().(type) {
    case ProductCreated:
        p.id = payload.ProductID
        p.userID = payload.UserID
        p.name = payload.Name
        p.category = payload.Category
        p.price = payload.Price
        p.quantity = payload.Quantity
        p.lowStockThreshold = payload.LowStockThreshold
        p.description = payload.Description
        p.status = StatusPending
    case ProductUpdated:
        p.name = payload.Name
        if p.status == StatusApproved {
            p.status = StatusPending
            p.approveReason = ApproveReason{}
        }
        if p.status == StatusRejected {
            p.status = StatusPending
            p.rejectionReason = RejectionReason{}
        }
    case ProductApproved:
        p.status = StatusApproved
        p.approveReason = payload.ApproveReason
    case ProductRejected:
        p.status = StatusRejected
        p.rejectionReason = payload.RejectionReason
	case ProductAutoApproved:
		p.status = StatusApproved
		p.approveReason = payload.ApproveReason
		p.name = payload.Name
	case ProductAutoRejected:
		p.status = StatusRejected
		p.rejectionReason = payload.RejectionReason
	case ProductDeleted:
        p.status = StatusDeleted
    case ProductRestored:
        p.status = StatusPending
	case ProductPriceChanged:
		if priceChangeExceeds30Percent(p.price, payload.Price) {
			p.status = StatusPending
			p.approveReason = ApproveReason{}
			p.rejectionReason = RejectionReason{}
		}
		p.price = payload.Price
    case ProductQuantityChanged:
        p.quantity = payload.Quantity
    case ProductCategoryChanged:
        p.category = payload.Category
    case ProductDescriptionChanged:
        p.description = payload.Description
    case ProductBlocked:
        p.status = StatusBlocked
    case ProductUnblocked:
        p.status = StatusPending
    }

    p.version = event.Version()
    p.events = append(p.events, event)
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

func (p *Product) CreatedAt() string {
	return p.createdAt
}

func (p *Product) UpdatedAt() string {
	return p.updatedAt
}

// SetTimestamps устанавливает даты создания и последнего изменения при восстановлении из БД.
func (p *Product) SetTimestamps(createdAt string, updatedAt *string) {
	p.createdAt = createdAt
	if updatedAt != nil {
		p.updatedAt = *updatedAt
	}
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
