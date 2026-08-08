package domain

import (
	"errors"
	"strings"

	pkgdomain "architecture-bricks/pkg/optimistic-locking/business-events/domain"

	"github.com/google/uuid"
)

var (
	ErrInvalidProductID     = errors.New("invalid product id")
	ErrInvalidUserID        = errors.New("invalid user id")
	ErrProductNameRequired  = errors.New("product name is required")
	ErrProductAlreadyExists = errors.New("product already exists")
	ErrProductNotFound      = errors.New("product not found")
	ErrProductNameNotChanged = errors.New("product name has not changed")
	ErrProductAlreadyChanged = errors.New("product already changed by other request")
	ErrProductAlreadyApproved = errors.New("product already approved")
	ErrProductAlreadyRejected = errors.New("product already rejected")
	ErrProductAlreadyDeleted = errors.New("product already deleted")
	ErrProductPriceRequired = errors.New("product price is required")
	ErrProductQuantityRequired = errors.New("product quantity is required")
	ErrProductNameTooLong = errors.New("product name too long")
	ErrProductPriceExceeded = errors.New("product price exceeds maximum")
	ErrSelfModeration = errors.New("cannot moderate own product")
	ErrRejectReasonTooShort = errors.New("reject reason must be at least 10 characters")
	ErrProductNotDeleted = errors.New("product not deleted")
	ErrProductBlocked = errors.New("product blocked")
	ErrSecondRejectReasonTooShort = errors.New("reject reason must be at least 50 characters for repeated rejection")
	ErrProductCannotBeApproved = errors.New("product cannot be approved")
)

const MaxProductPrice uint64 = 10_000_000

type ProductStatus string

const (
	StatusPending  ProductStatus = "pending"
	StatusApproved ProductStatus = "approved"
	StatusRejected ProductStatus = "rejected"
	StatusDeleted  ProductStatus = "deleted"
	StatusBlocked  ProductStatus = "blocked"
)

type Product struct {
	id              string
	name            string
	userID          string
	category        string
	price           uint64
	quantity        uint64
	lowStockThreshold uint64
	description     string
	idempotencyKey  string
	rejectionCount  int
	status          ProductStatus
	approveReason   ProductApproveReason
	rejectionReason ProductRejectionReason
	version         int64
	events          []pkgdomain.Event
	persisted       bool
	createdAt       string
	updatedAt       string
}

var _ pkgdomain.Entity = (*Product)(nil)

func NewProduct(id string) (*Product, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrInvalidProductID
	}

	return &Product{
		id:      id,
		status:  StatusPending,
		version: 0,
	}, nil
}

func (p *Product) Create(name, userID, category string, price, quantity, lowStockThreshold uint64, description, idempotencyKey string, requirePriceQuantity bool) error {
	if _, err := uuid.Parse(userID); err != nil {
		return ErrInvalidUserID
	}
	name = normalizeName(name)
	if name == "" {
		return ErrProductNameRequired
	}
	if len(name) > 200 {
		return ErrProductNameTooLong
	}
	if requirePriceQuantity {
		if price == 0 {
			return ErrProductPriceRequired
		}
		if quantity == 0 {
			return ErrProductQuantityRequired
		}
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(1, ProductCreated{Name: name, UserID: userID, Category: category, Price: price, Quantity: quantity, LowStockThreshold: lowStockThreshold, Description: description, IdempotencyKey: idempotencyKey}))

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

func (p *Product) Description() string {
	return p.description
}

func (p *Product) SetTimestamps(createdAt, updatedAt string) {
	p.createdAt = createdAt
	p.updatedAt = updatedAt
}

func (p *Product) CreatedAt() string {
	return p.createdAt
}

func (p *Product) IdempotencyKey() string {
	return p.idempotencyKey
}

func (p *Product) UpdatedAt() string {
	return p.updatedAt
}

func (p *Product) Persisted() bool {
	return p.persisted
}

func (p *Product) MarkPersisted() {
	p.persisted = true
}

func (p *Product) RestoreState(name, userID, category, description string, price, quantity, lowStockThreshold uint64, status ProductStatus, approveReason ProductApproveReason, rejectionReason ProductRejectionReason, version int64) {
	p.name = name
	p.userID = userID
	p.category = category
	p.description = description
	p.price = price
	p.quantity = quantity
	p.lowStockThreshold = lowStockThreshold
	p.status = status
	p.approveReason = approveReason
	p.rejectionReason = rejectionReason
	p.version = version
	p.persisted = true
}

func (p *Product) UpdateName(newName string) error {
	newName = normalizeName(newName)
	if newName == p.name {
		return ErrProductNameNotChanged
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductNameUpdated{Name: newName}))

	return nil
}

func normalizeName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

func isBigPriceChange(oldPrice, newPrice uint64) bool {
	if oldPrice == 0 {
		return false
	}
	if newPrice > uint64(float64(oldPrice)*1.3) {
		return true
	}
	if newPrice < uint64(float64(oldPrice)*0.7) {
		return true
	}
	return false
}

func (p *Product) Approve(moderatorID, reason string) error {
	if p.status == StatusApproved {
		return ErrProductAlreadyApproved
	}
	if p.status == StatusRejected {
		return ErrProductCannotBeApproved
	}
	if moderatorID == p.userID {
		return ErrSelfModeration
	}

	approveReason := ApproveReasonModerator
	if reason != "" {
		approveReason = ProductApproveReason(reason)
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductApproved{
		ModeratorID:   moderatorID,
		ApproveReason: approveReason,
	}))

	return nil
}

func (p *Product) Reject(moderatorID, reason string) error {
	if p.status == StatusRejected {
		return ErrProductAlreadyRejected
	}

	rejectionReason := RejectionReasonModerator
	if reason != "" {
		if p.rejectionCount >= 1 {
			if len(reason) < 50 {
				return ErrSecondRejectReasonTooShort
			}
		} else if len(reason) < 10 {
			return ErrRejectReasonTooShort
		}
		rejectionReason = ProductRejectionReason(reason)
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductRejected{
		ModeratorID:     moderatorID,
		RejectionReason: rejectionReason,
	}))

	return nil
}

func (p *Product) AutoApprove() error {
	if p.name != "Кот" && p.name != "Собака" {
		return nil
	}
	if p.price > 5000 {
		return nil
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductAutoApproved{ApproveReason: ApproveReasonAuto}))

	return nil
}

func (p *Product) AutoReject() error {
	description := strings.ToLower(p.description)
	if strings.Contains(description, "бесплатно") || strings.Contains(description, "гарантия 100%") {
		p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductAutoRejected{RejectionReason: RejectionReasonAuto}))
	}

	return nil
}

func (p *Product) Delete(reason string) error {
	if p.status == StatusBlocked {
		return ErrProductBlocked
	}
	if p.status == StatusDeleted {
		return ErrProductAlreadyDeleted
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductDeleted{Reason: reason}))

	return nil
}

func (p *Product) Restore() error {
	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductRestored{}))

	return nil
}

func (p *Product) UpdatePrice(price uint64) error {
	if price > MaxProductPrice {
		return ErrProductPriceExceeded
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductPriceUpdated{Price: price}))

	return nil
}

func (p *Product) UpdateQuantity(quantity uint64) error {
	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductQuantityUpdated{Quantity: quantity}))

	return nil
}

func (p *Product) Block(reason string) error {
	if p.status == StatusDeleted {
		return ErrProductNotDeleted
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductBlocked{Reason: reason}))

	return nil
}

func (p *Product) Unblock() error {
	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductUnblocked{}))

	return nil
}

func (p *Product) UpdateCategory(category string) error {
	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductCategoryUpdated{Category: category}))

	return nil
}

func (p *Product) UpdateDescription(description string) error {
	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductDescriptionUpdated{Description: description}))

	return nil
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

func (p *Product) Version() int64 {
	return p.version
}

func (p *Product) EventList() []pkgdomain.Event {
	return p.events
}

func (p *Product) CleanEventList() {
	p.events = nil
}

func (p *Product) AddAndApplyEvent(event pkgdomain.Event) {
	p.events = append(p.events, event)

	switch event.Payload().(type) {
	case ProductCreated:
		created := event.Payload().(ProductCreated)
		p.name = created.Name
		p.userID = created.UserID
		p.category = created.Category
		p.price = created.Price
		p.quantity = created.Quantity
		p.lowStockThreshold = created.LowStockThreshold
		p.description = created.Description
		p.idempotencyKey = created.IdempotencyKey
		p.status = StatusPending
		p.version = event.Version()
	case ProductNameUpdated:
		updated := event.Payload().(ProductNameUpdated)
		p.name = updated.Name
		p.version = event.Version()
		if p.status == StatusApproved || p.status == StatusRejected {
			p.status = StatusPending
			p.approveReason = ""
			p.rejectionReason = ""
		}
	case ProductApproved:
		approved := event.Payload().(ProductApproved)
		p.status = StatusApproved
		p.approveReason = approved.ApproveReason
		p.version = event.Version()
	case ProductAutoApproved:
		auto := event.Payload().(ProductAutoApproved)
		p.status = StatusApproved
		p.approveReason = auto.ApproveReason
		p.version = event.Version()
	case ProductRejected:
		rejected := event.Payload().(ProductRejected)
		p.status = StatusRejected
		p.rejectionReason = rejected.RejectionReason
		p.rejectionCount++
		p.version = event.Version()
	case ProductAutoRejected:
		auto := event.Payload().(ProductAutoRejected)
		p.status = StatusRejected
		p.rejectionReason = auto.RejectionReason
		p.version = event.Version()
	case ProductDeleted:
		p.status = StatusDeleted
		p.version = event.Version()
	case ProductRestored:
		p.status = StatusPending
		p.approveReason = ""
		p.rejectionReason = ""
		p.version = event.Version()
	case ProductPriceUpdated:
		updated := event.Payload().(ProductPriceUpdated)
		if isBigPriceChange(p.price, updated.Price) {
			p.status = StatusPending
			p.approveReason = ""
			p.rejectionReason = ""
		}
		p.price = updated.Price
		p.version = event.Version()
	case ProductQuantityUpdated:
		updated := event.Payload().(ProductQuantityUpdated)
		p.quantity = updated.Quantity
		p.version = event.Version()
	case ProductBlocked:
		p.status = StatusBlocked
		p.version = event.Version()
	case ProductUnblocked:
		p.status = StatusPending
		p.approveReason = ""
		p.rejectionReason = ""
		p.version = event.Version()
	case ProductCategoryUpdated:
		updated := event.Payload().(ProductCategoryUpdated)
		p.category = updated.Category
		p.version = event.Version()
	case ProductDescriptionUpdated:
		updated := event.Payload().(ProductDescriptionUpdated)
		p.description = updated.Description
		p.version = event.Version()
	}
}
