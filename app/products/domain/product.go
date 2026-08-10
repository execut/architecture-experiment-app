package domain

import (
	"strings"
	"unicode/utf8"

	biz "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
	vo "architecture-bricks/pkg/optimistic-locking/value-objects/domain"
)

var _ biz.Entity = (*Product)(nil)

type Product struct {
	id              ProductID
	user            User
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
	idempotencyKey  string
	version         vo.Version
	events          []biz.Event
}

func NewProduct(id ProductID) *Product {
	return &Product{id: id, version: vo.NewInitialVersion()}
}

func (p *Product) Create(name string, user User, category ProductCategory, price ProductPrice, quantity ProductQuantity, description ProductDescription) error {
	productName, err := NewProductName(name)
	if err != nil {
		return err
	}

	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductCreatedPayload{
		Name:        productName.Value(),
		User:        user.Value(),
		Category:    category.Value(),
		Price:       price.Value(),
		Quantity:    quantity.Value(),
		Description: description.Value(),
	}))

	p.AutoApproveIfEligible()
	p.AutoRejectIfFraudulent()

	return nil
}

func (p *Product) Rename(name string, user User) error {
	newName, err := NewProductName(name)
	if err != nil {
		return err
	}

	if p.name.Value() == newName.Value() {
		return ErrProductNameNotChanged
	}

	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductRenamedPayload{
		OldName: p.name.Value(),
		NewName: newName.Value(),
		User:    user.Value(),
	}))

	p.AutoApproveIfEligible()

	return nil
}

func (p *Product) AutoApproveIfEligible() {
	if p.name.Value() != "Кот" && p.name.Value() != "Собака" {
		return
	}

	if p.price.Value() > maxAutoApprovePrice {
		return
	}

	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductAutoApprovedPayload{
		ApproveReason: string(ProductApproveReasonAuto),
	}))
}

func (p *Product) Delete(reason string) error {
	if p.status == ProductStatusBlocked {
		return ErrProductCannotBeDeleted
	}

	if p.status == ProductStatusDeleted {
		return ErrProductAlreadyDeleted
	}

	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductDeletedPayload{
		User:   p.user.Value(),
		Reason: reason,
	}))

	return nil
}

func (p *Product) Restore() {
	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductRestoredPayload{
		User: p.user.Value(),
	}))
}

func (p *Product) UpdatePrice(price ProductPrice) {
	oldPrice := p.price.Value()
	newPrice := price.Value()

	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductPriceChangedPayload{
		Price: newPrice,
	}))

	if isLargePriceChange(oldPrice, newPrice) {
		p.status = ProductStatusPending
		p.approveReason = ""
		p.rejectionReason = ""
	}
}

func isLargePriceChange(oldPrice, newPrice uint64) bool {
	if oldPrice == 0 {
		return false
	}

	threshold := oldPrice * 30 / 100
	if newPrice > oldPrice {
		return newPrice > oldPrice+threshold
	}

	return newPrice < oldPrice-threshold
}

func (p *Product) UpdateQuantity(quantity ProductQuantity) {
	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductQuantityChangedPayload{
		Quantity: quantity.Value(),
	}))
}

func (p *Product) UpdateCategory(category ProductCategory) {
	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductCategoryChangedPayload{
		Category: category.Value(),
	}))
}

func (p *Product) UpdateDescription(description ProductDescription) {
	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductDescriptionChangedPayload{
		Description: description.Value(),
	}))

	p.AutoRejectIfFraudulent()
}

func (p *Product) AutoRejectIfFraudulent() {
	description := strings.ToLower(p.description.Value())
	for _, keyword := range fraudulentKeywords {
		if strings.Contains(description, strings.ToLower(keyword)) {
			p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductRejectedPayload{
				ModeratorID:     "",
				RejectionReason: string(ProductRejectionReasonAuto),
			}))

			return
		}
	}
}

func (p *Product) Block(moderator Moderator, reason string) error {
	if p.status == ProductStatusDeleted {
		return ErrProductCannotBeBlocked
	}

	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductBlockedPayload{
		ModeratorID: moderator.Value(),
		Reason:      reason,
	}))

	return nil
}

func (p *Product) Unblock(moderator Moderator) {
	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductUnblockedPayload{
		ModeratorID: moderator.Value(),
	}))
}

func (p *Product) Approve(moderator Moderator, reason string) error {
	if p.rejectionReason == ProductRejectionReasonAuto {
		return ErrProductCannotBeApproved
	}

	if p.user.Value() == moderator.Value() {
		return ErrSelfModeration
	}

	if p.status == ProductStatusApproved {
		return ErrProductAlreadyApproved
	}

	if reason == "" {
		reason = string(ProductApproveReasonModerator)
	}

	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductApprovedPayload{
		ModeratorID:   moderator.Value(),
		ApproveReason: reason,
	}))

	return nil
}

func (p *Product) Reject(moderator Moderator, reason string) error {
	if p.status == ProductStatusRejected {
		return ErrProductAlreadyRejected
	}

	if reason == "" {
		reason = string(ProductRejectionReasonModerator)
	} else if utf8.RuneCountInString(reason) < minRejectReasonLength {
		return ErrRejectReasonTooShort
	}

	p.AddAndApplyEvent(biz.NewEvent(p.version.Next(), ProductRejectedPayload{
		ModeratorID:     moderator.Value(),
		RejectionReason: reason,
	}))

	return nil
}

func (p *Product) EventList() []biz.Event {
	return p.events
}

func (p *Product) AddAndApplyEvent(event biz.Event) {
	p.events = append(p.events, event)
	p.version = event.Version()

	switch payload := event.Payload().(type) {
	case ProductCreatedPayload:
		name, _ := NewProductName(payload.Name)
		p.name = name
		p.user, _ = NewUser(payload.User)
		p.category = NewProductCategory(payload.Category)
		p.price, _ = NewProductPrice(payload.Price)
		p.quantity = NewProductQuantity(payload.Quantity)
		p.description = NewProductDescription(payload.Description)
		p.status = ProductStatusPending
	case ProductRenamedPayload:
		name, _ := NewProductName(payload.NewName)
		p.name = name
		p.status = ProductStatusPending
		p.approveReason = ""
		p.rejectionReason = ""
	case ProductApprovedPayload:
		p.status = ProductStatusApproved
		p.approveReason = ProductApproveReason(payload.ApproveReason)
		p.rejectionReason = ""
	case ProductRejectedPayload:
		p.status = ProductStatusRejected
		p.rejectionReason = ProductRejectionReason(payload.RejectionReason)
		p.approveReason = ""
	case ProductAutoApprovedPayload:
		p.status = ProductStatusApproved
		p.approveReason = ProductApproveReason(payload.ApproveReason)
		p.rejectionReason = ""
	case ProductDeletedPayload:
		p.status = ProductStatusDeleted
	case ProductRestoredPayload:
		p.status = ProductStatusPending
		p.approveReason = ""
		p.rejectionReason = ""
	case ProductPriceChangedPayload:
		p.price, _ = NewProductPrice(payload.Price)
	case ProductQuantityChangedPayload:
		p.quantity = NewProductQuantity(payload.Quantity)
	case ProductCategoryChangedPayload:
		p.category = NewProductCategory(payload.Category)
	case ProductDescriptionChangedPayload:
		p.description = NewProductDescription(payload.Description)
	case ProductBlockedPayload:
		p.status = ProductStatusBlocked
	case ProductUnblockedPayload:
		p.status = ProductStatusPending
		p.approveReason = ""
		p.rejectionReason = ""
	}
}

func (p *Product) CleanEventList() {
	p.events = nil
}

func (p *Product) ID() string {
	return p.id.Value()
}

func (p *Product) UserID() string {
	return p.user.Value()
}

func (p *Product) Name() string {
	return p.name.Value()
}

func (p *Product) Category() string {
	return p.category.Value()
}

func (p *Product) Price() uint64 {
	return p.price.Value()
}

func (p *Product) Quantity() uint64 {
	return p.quantity.Value()
}

func (p *Product) Description() string {
	return p.description.Value()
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

func (p *Product) SetIdempotencyKey(key string) {
	p.idempotencyKey = key
}

func (p *Product) IdempotencyKey() string {
	return p.idempotencyKey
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
