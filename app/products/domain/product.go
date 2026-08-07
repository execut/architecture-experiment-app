package domain

import (
    "errors"
    "strings"
    "unicode"
    "unicode/utf8"

    eventdomain "architecture-bricks/pkg/optimistic-locking/business-events/domain"

    "github.com/google/uuid"
)

var (
	ErrInvalidProductID       = errors.New("invalid product id")
	ErrInvalidUserID          = errors.New("invalid user id")
	ErrProductNameRequired    = errors.New("product name is required")
	ErrProductAlreadyExists   = errors.New("product already exists")
	ErrProductNotFound        = errors.New("product not found")
	ErrProductNameNotChanged  = errors.New("product name has not changed")
	ErrProductAlreadyChanged  = errors.New("product already changed by other request")
	ErrProductAlreadyApproved = errors.New("product already approved")
	ErrProductAlreadyRejected = errors.New("product already rejected")
    ErrProductAlreadyDeleted  = errors.New("product already deleted")
    ErrProductPriceRequired   = errors.New("product price is required")
    ErrProductQuantityRequired = errors.New("product quantity is required")
    ErrProductNameTooLong      = errors.New("product name too long")
    ErrProductNameInvalidChars = errors.New("product name contains invalid characters")
)

var _ eventdomain.Entity = (*Product)(nil)

type Product struct {
	id                string
	name              string
	userID            string
	category          string
	price             uint64
	quantity          uint64
	lowStockThreshold uint64
	status            string
	approveReason     string
	rejectionReason   string
	version           int64
	eventList         []eventdomain.Event
}

func NewProduct(id string) (*Product, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrInvalidProductID
	}

	return &Product{id: id}, nil
}

func (p *Product) Create(name string, userID string, category string, price uint64, quantity uint64, lowStockThreshold uint64, requirePriceQuantity bool) error {
    name = normalizeName(name)
    if name == "" {
        return ErrProductNameRequired
    }

    if utf8.RuneCountInString(name) > 200 {
        return ErrProductNameTooLong
    }

    if !hasValidNameChars(name) {
        return ErrProductNameInvalidChars
    }

    if _, err := uuid.Parse(userID); err != nil {
        return ErrInvalidUserID
    }

    if requirePriceQuantity {
        if price == 0 {
            return ErrProductPriceRequired
        }
        if quantity == 0 {
            return ErrProductQuantityRequired
        }
    }

    p.AddAndApplyEvent(eventdomain.NewEvent(1, ProductCreated{Name: name, UserID: userID, Category: category, Price: price, Quantity: quantity, LowStockThreshold: lowStockThreshold}))

	if name == "Кот" || name == "Собака" {
		p.AddAndApplyEvent(eventdomain.NewEvent(p.version+1, ProductAutoApproved{Name: name, ApproveReason: "Auto"}))
	}

	return nil
}

func (p *Product) UpdateName(name string) error {
	name = normalizeName(name)
	if name == "" {
		return ErrProductNameRequired
	}

	if name == p.name {
		return ErrProductNameNotChanged
	}

	p.AddAndApplyEvent(eventdomain.NewEvent(p.version+1, ProductUpdated{Name: name}))

	return nil
}

func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func hasValidNameChars(name string) bool {
    for _, r := range name {
        if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsSpace(r) {
            return false
        }
    }

    return true
}

func (p *Product) Approve(moderatorID string, reason string) error {
	if p.status == "approved" {
		return ErrProductAlreadyApproved
	}

	if _, err := uuid.Parse(moderatorID); err != nil {
		return ErrInvalidUserID
	}

	if reason == "" {
		reason = "Moderator"
	}

	p.AddAndApplyEvent(eventdomain.NewEvent(p.version+1, ProductApproved{Name: p.name, ApproveReason: reason, ModeratorID: moderatorID}))

	return nil
}

func (p *Product) Reject(moderatorID string, reason string) error {
	if p.status == "rejected" {
		return ErrProductAlreadyRejected
	}

	if _, err := uuid.Parse(moderatorID); err != nil {
		return ErrInvalidUserID
	}

	if reason == "" {
		reason = "Moderator"
	}

	p.AddAndApplyEvent(eventdomain.NewEvent(p.version+1, ProductRejected{Name: p.name, RejectionReason: reason, ModeratorID: moderatorID}))

	return nil
}

func (p *Product) Delete() error {
	if p.status == "deleted" {
		return ErrProductAlreadyDeleted
	}

	p.AddAndApplyEvent(eventdomain.NewEvent(p.version+1, ProductDeleted{UserID: p.userID}))

	return nil
}

func (p *Product) Restore() error {
	p.AddAndApplyEvent(eventdomain.NewEvent(p.version+1, ProductRestored{UserID: p.userID}))

	return nil
}

func (p *Product) UpdatePrice(price uint64) error {
	p.AddAndApplyEvent(eventdomain.NewEvent(p.version+1, ProductPriceChanged{Price: price}))

	return nil
}

func (p *Product) UpdateQuantity(quantity uint64) error {
	p.AddAndApplyEvent(eventdomain.NewEvent(p.version+1, ProductQuantityChanged{Quantity: quantity}))

	return nil
}

func (p *Product) Block(moderatorID string) error {
    if _, err := uuid.Parse(moderatorID); err != nil {
        return ErrInvalidUserID
    }

    p.AddAndApplyEvent(eventdomain.NewEvent(p.version+1, ProductBlocked{ModeratorID: moderatorID}))

    return nil
}

func (p *Product) Unblock(moderatorID string) error {
    if _, err := uuid.Parse(moderatorID); err != nil {
        return ErrInvalidUserID
    }

    p.AddAndApplyEvent(eventdomain.NewEvent(p.version+1, ProductUnblocked{ModeratorID: moderatorID}))

    return nil
}

func (p *Product) ID() string {
	return p.id
}

func (p *Product) Name() string {
	return p.name
}

func (p *Product) UserID() string {
	return p.userID
}

func (p *Product) Category() string {
	return p.category
}

func (p *Product) Price() uint64 {
	return p.price
}

func (p *Product) Quantity() uint64 {
	return p.quantity
}

func (p *Product) LowStockThreshold() uint64 {
	return p.lowStockThreshold
}

func (p *Product) Status() string {
	return p.status
}

func (p *Product) ApproveReason() string {
	return p.approveReason
}

func (p *Product) RejectionReason() string {
	return p.rejectionReason
}

func (p *Product) Version() int64 {
	return p.version
}

func (p *Product) EventList() []eventdomain.Event {
	return p.eventList
}

func (p *Product) AddAndApplyEvent(event eventdomain.Event) {
	switch payload := event.Payload().(type) {
	case ProductCreated:
		p.name = payload.Name
		p.userID = payload.UserID
		p.category = payload.Category
		p.price = payload.Price
		p.quantity = payload.Quantity
		p.lowStockThreshold = payload.LowStockThreshold
		p.status = "pending"
		p.version = event.Version()
	case ProductUpdated:
		p.name = payload.Name
		if p.status == "approved" {
			p.status = "pending"
			p.approveReason = ""
		}
		if p.status == "rejected" {
			p.status = "pending"
			p.rejectionReason = ""
		}
		p.version = event.Version()
	case ProductApproved:
		p.status = "approved"
		p.approveReason = payload.ApproveReason
		p.version = event.Version()
	case ProductRejected:
		p.status = "rejected"
		p.rejectionReason = payload.RejectionReason
		p.version = event.Version()
	case ProductAutoApproved:
		p.status = "approved"
		p.approveReason = payload.ApproveReason
		p.version = event.Version()
	case ProductDeleted:
		p.status = "deleted"
		p.version = event.Version()
	case ProductRestored:
		p.status = "pending"
		p.version = event.Version()
	case ProductPriceChanged:
		p.price = payload.Price
		p.version = event.Version()
    case ProductQuantityChanged:
        p.quantity = payload.Quantity
        p.version = event.Version()
    case ProductBlocked:
        p.status = "blocked"
        p.version = event.Version()
    case ProductUnblocked:
        p.status = "pending"
        p.version = event.Version()
    }

	p.eventList = append(p.eventList, event)
}

func (p *Product) CleanEventList() {
	p.eventList = nil
}

func (p *Product) ApplySnapshot(name string, userID string, category string, price uint64, quantity uint64, lowStockThreshold uint64, status string, approveReason string, rejectionReason string) {
	p.name = name
	p.userID = userID
	p.category = category
	p.price = price
	p.quantity = quantity
	p.lowStockThreshold = lowStockThreshold
	p.status = status
	p.approveReason = approveReason
	p.rejectionReason = rejectionReason
}
