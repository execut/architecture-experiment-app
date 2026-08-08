package domain

import (
	"errors"
	"strings"
	"unicode/utf8"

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
	ErrProductAlreadyDeleted  = errors.New("product already deleted")
	ErrProductNotDeleted      = errors.New("product not deleted")
	ErrProductAlreadyBlocked  = errors.New("product already blocked")
	ErrProductNotBlocked      = errors.New("product not blocked")
	ErrProductBlocked         = errors.New("product blocked")
	ErrProductPriceRequired   = errors.New("product price is required")
	ErrProductQuantityRequired = errors.New("product quantity is required")
	ErrProductNameTooLong     = errors.New("product name too long")
	ErrProductPriceExceeded   = errors.New("product price exceeds maximum")
	ErrProductCannotBeApproved = errors.New("product cannot be approved")
	ErrSelfModeration         = errors.New("cannot moderate own product")
	ErrRejectReasonTooShort   = errors.New("reject reason must be at least 10 characters")
	ErrSecondRejectReasonTooShort = errors.New("reject reason must be at least 50 characters for repeated rejection")
	ErrInvalidModeratorID    = errors.New("invalid moderator id")
)

var _ pkgdomain.Entity = (*Product)(nil)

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
	id              uuid.UUID
	name            string
	userID          uuid.UUID
	category        string
	description     string
	price           uint64
	quantity        uint64
	lowStock        uint64
	status          ProductStatus
	approveReason   ProductApproveReason
	rejectionReason ProductRejectionReason
	createdAt       string
	updatedAt       string
	idempotencyKey  string
	version         int64
	events          []pkgdomain.Event
}

func NewProduct(productID string, userID string) (*Product, error) {
	id, err := uuid.Parse(productID)
	if err != nil {
		return nil, ErrInvalidProductID
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrInvalidUserID
	}

	return &Product{
		id:     id,
		userID: uid,
		status: ProductStatusPending,
	}, nil
}

func LoadProduct(productID string, name string, userID string, category string, description string, price uint64, quantity uint64, lowStock uint64, status ProductStatus, approveReason ProductApproveReason, rejectionReason ProductRejectionReason, createdAt string, updatedAt string, version int64) (*Product, error) {
	id, err := uuid.Parse(productID)
	if err != nil {
		return nil, ErrInvalidProductID
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrInvalidUserID
	}

	return &Product{
		id:              id,
		name:            name,
		userID:          uid,
		category:        category,
		description:     description,
		price:           price,
		quantity:        quantity,
		lowStock:        lowStock,
		status:          status,
		approveReason:   approveReason,
		rejectionReason: rejectionReason,
		createdAt:       createdAt,
		updatedAt:       updatedAt,
		version:         version,
	}, nil
}

func (p *Product) Create(name string, category string, description string, price uint64, quantity uint64, lowStock uint64, requirePriceQuantity bool) error {
	name = normalizeName(name)
	if name == "" {
		return ErrProductNameRequired
	}
	if utf8.RuneCountInString(name) > 200 {
		return ErrProductNameTooLong
	}

	if requirePriceQuantity && price == 0 {
		return ErrProductPriceRequired
	}
	if requirePriceQuantity && quantity == 0 {
		return ErrProductQuantityRequired
	}

	p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductCreated{
		ProductID:         p.id.String(),
		Name:              name,
		Category:          category,
		Price:             price,
		Quantity:          quantity,
		LowStockThreshold: lowStock,
		Description:       description,
	}))

	if autoApproveName(name) && price <= 5000 {
		p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductAutoApproved{
			Name:          name,
			ApproveReason: ProductApproveReasonAuto,
		}))
	}

	if hasForbiddenKeyword(description) {
		p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductRejected{
			Name:            name,
			RejectionReason: ProductRejectionReasonAuto,
		}))
	}

	return nil
}

func hasForbiddenKeyword(description string) bool {
	lower := strings.ToLower(description)

	return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

func normalizeName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

func autoApproveName(name string) bool {
	switch name {
	case "Кот", "Собака":
		return true
	default:
		return false
	}
}

func (p *Product) UpdateExtended(name string, category *string, price *uint64, quantity *uint64, description *string) error {
	name = normalizeName(name)
	if name == "" {
		return ErrProductNameRequired
	}

	if name == p.name && category == nil && price == nil && quantity == nil && description == nil {
		return ErrProductNameNotChanged
	}

	p.name = name
	if category != nil {
		p.category = *category
	}
	if price != nil {
		p.price = *price
	}
	if quantity != nil {
		p.quantity = *quantity
	}
	if description != nil {
		p.description = *description
	}

	p.status = ProductStatusPending
	p.approveReason = ""
	p.rejectionReason = ""

	p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductExtendedUpdated{
		Name:        p.name,
		Category:    p.category,
		Price:       p.price,
		Quantity:    p.quantity,
		Description: p.description,
	}))

	if hasForbiddenKeyword(p.description) {
		p.status = ProductStatusRejected
		p.rejectionReason = ProductRejectionReasonAuto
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

	p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductUpdated{
		Name: name,
	}))

	return nil
}

func (p *Product) Approve(moderatorID string, reason string) error {
	if p.status == ProductStatusApproved {
		return ErrProductAlreadyApproved
	}
	if p.status == ProductStatusRejected {
		return ErrProductCannotBeApproved
	}
	if p.status != ProductStatusPending {
		return ErrProductCannotBeApproved
	}

	moderator, err := uuid.Parse(moderatorID)
	if err != nil {
		return ErrInvalidModeratorID
	}
	if moderator.String() == p.userID.String() {
		return ErrSelfModeration
	}

	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = string(ProductApproveReasonModerator)
	}

	p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductApproved{
		ModeratorID:   moderator.String(),
		Name:          p.name,
		ApproveReason: ProductApproveReason(reason),
	}))

	return nil
}

func (p *Product) Reject(moderatorID string, reason string, isRepeat bool) error {
	if p.status == ProductStatusRejected {
		return ErrProductAlreadyRejected
	}

	moderator, err := uuid.Parse(moderatorID)
	if err != nil {
		return ErrInvalidModeratorID
	}

	reason = strings.TrimSpace(reason)
	if reason != "" {
		if isRepeat && utf8.RuneCountInString(reason) < 50 {
			return ErrSecondRejectReasonTooShort
		}
		if utf8.RuneCountInString(reason) < 10 {
			return ErrRejectReasonTooShort
		}
	}
	if reason == "" {
		reason = string(ProductRejectionReasonModerator)
	}

	p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductRejected{
		ModeratorID:    moderator.String(),
		Name:           p.name,
		RejectionReason: ProductRejectionReason(reason),
	}))

	return nil
}

func (p *Product) Delete(reason string) error {
	if p.status == ProductStatusBlocked {
		return ErrProductBlocked
	}
	if p.status == ProductStatusDeleted {
		return ErrProductAlreadyDeleted
	}

	p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductDeleted{
		Reason: reason,
	}))

	return nil
}

func (p *Product) Restore() error {
	if p.status != ProductStatusDeleted {
		return ErrProductNotDeleted
	}

	p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductRestored{}))

	return nil
}

func (p *Product) UpdatePrice(price uint64) error {
	if price > 10_000_000 {
		return ErrProductPriceExceeded
	}

	oldPrice := p.price
	p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductPriceChanged{
		Price: price,
	}))

	if priceChangeExceeds30Percent(oldPrice, price) {
		p.status = ProductStatusPending
		p.approveReason = ""
		p.rejectionReason = ""
	}

	return nil
}

func priceChangeExceeds30Percent(oldPrice uint64, newPrice uint64) bool {
	if oldPrice == 0 {
		return newPrice > 0
	}

	increase := newPrice > oldPrice*130/100
	decrease := newPrice < oldPrice*70/100

	return increase || decrease
}

func (p *Product) UpdateQuantity(quantity uint64) error {
	p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductQuantityChanged{
		Quantity: quantity,
	}))

	return nil
}

func (p *Product) Block(moderatorID string, reason string) error {
	if p.status == ProductStatusDeleted {
		return ErrProductAlreadyDeleted
	}
	if p.status == ProductStatusBlocked {
		return ErrProductAlreadyBlocked
	}

	moderator, err := uuid.Parse(moderatorID)
	if err != nil {
		return ErrInvalidModeratorID
	}

	reason = strings.TrimSpace(reason)

	p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductBlocked{
		ModeratorID: moderator.String(),
		Reason:      reason,
	}))

	return nil
}

func (p *Product) Unblock(moderatorID string) error {
	if p.status != ProductStatusBlocked {
		return ErrProductNotBlocked
	}

	moderator, err := uuid.Parse(moderatorID)
	if err != nil {
		return ErrInvalidModeratorID
	}

	p.addAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductUnblocked{
		ModeratorID: moderator.String(),
	}))

	return nil
}

func (p *Product) addAndApplyEvent(event pkgdomain.Event) {
	p.version = event.Version()
	p.events = append(p.events, event)
	p.applyEvent(event)
}

func (p *Product) applyEvent(event pkgdomain.Event) {
	switch payload := event.Payload().(type) {
	case ProductCreated:
		p.name = payload.Name
		p.category = payload.Category
		p.description = payload.Description
		p.price = payload.Price
		p.quantity = payload.Quantity
		p.lowStock = payload.LowStockThreshold
		p.status = ProductStatusPending
	case ProductUpdated:
		p.name = payload.Name
		p.status = ProductStatusPending
		p.approveReason = ""
		p.rejectionReason = ""
	case ProductExtendedUpdated:
		p.name = payload.Name
		p.category = payload.Category
		p.price = payload.Price
		p.quantity = payload.Quantity
		p.description = payload.Description
		p.status = ProductStatusPending
		p.approveReason = ""
		p.rejectionReason = ""
	case ProductApproved:
		p.status = ProductStatusApproved
		p.approveReason = payload.ApproveReason
	case ProductRejected:
		p.status = ProductStatusRejected
		p.rejectionReason = payload.RejectionReason
	case ProductAutoApproved:
		p.status = ProductStatusApproved
		p.approveReason = payload.ApproveReason
	case ProductDeleted:
		p.status = ProductStatusDeleted
	case ProductRestored:
		p.status = ProductStatusPending
		p.approveReason = ""
		p.rejectionReason = ""
	case ProductPriceChanged:
		p.price = payload.Price
	case ProductQuantityChanged:
		p.quantity = payload.Quantity
	case ProductBlocked:
		p.status = ProductStatusBlocked
	case ProductUnblocked:
		p.status = ProductStatusPending
	}
}

func (p *Product) ID() string {
	return p.id.String()
}

func (p *Product) UserID() string {
	return p.userID.String()
}

func (p *Product) Name() string {
	return p.name
}

func (p *Product) Category() string {
	return p.category
}

func (p *Product) Description() string {
	return p.description
}

func (p *Product) Price() uint64 {
	return p.price
}

func (p *Product) Quantity() uint64 {
	return p.quantity
}

func (p *Product) LowStockThreshold() uint64 {
	return p.lowStock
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

func (p *Product) AddAndApplyEvent(event pkgdomain.Event) {
	p.addAndApplyEvent(event)
}

func (p *Product) CleanEventList() {
	p.events = nil
}
