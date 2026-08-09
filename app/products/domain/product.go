package domain

import (
	"errors"
	"strings"

	businessevents "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
	version "architecture-bricks/pkg/optimistic-locking/value-objects/domain"
)

var _ businessevents.Entity = (*Product)(nil)

var ErrProductNameNotChanged = errors.New("product name has not changed")
var ErrProductAlreadyApproved = errors.New("product already approved")
var ErrProductAlreadyRejected = errors.New("product already rejected")
var ErrProductAlreadyDeleted = errors.New("product already deleted")
var ErrProductPriceRequired = errors.New("product price is required")
var ErrProductQuantityRequired = errors.New("product quantity is required")
var ErrSelfModeration = errors.New("cannot moderate own product")
var ErrProductBlocked = errors.New("product blocked")
var ErrProductCannotBeApproved = errors.New("product cannot be approved")

// ValidateRequiredPriceQuantity проверяет, что цена и количество заданы, когда это обязательно.
func ValidateRequiredPriceQuantity(price Price, quantity Quantity) error {
	if price.Value() == 0 {
		return ErrProductPriceRequired
	}
	if quantity.Value() == 0 {
		return ErrProductQuantityRequired
	}

	return nil
}

// Product — агрегат товара.
type Product struct {
	id              ProductID
	userID          UserID
	name            Name
	category        Category
	price           Price
	quantity        Quantity
	description     Description
	status          Status
	approveReason   ApproveReason
	rejectionReason RejectionReason
	rejections      uint64
	version         version.Version
	events          []businessevents.Event
}

func NewProduct(id ProductID) *Product {
	return &Product{
		id:      id,
		status:  StatusPending,
		version: version.NewInitialVersion(),
	}
}

// RestoreProduct восстанавливает товар из текущего состояния хранилища.
func RestoreProduct(id ProductID, name Name, userID UserID, category Category, price Price, quantity Quantity, description Description, status Status, approveReason ApproveReason, rejectionReason RejectionReason, version version.Version) *Product {
	return &Product{
		id:              id,
		name:            name,
		userID:          userID,
		category:        category,
		price:           price,
		quantity:        quantity,
		description:     description,
		status:          status,
		approveReason:   approveReason,
		rejectionReason: rejectionReason,
		version:         version,
	}
}

// Create создаёт товар и порождает событие создания.
func (p *Product) Create(name Name, userID UserID, category Category, price Price, quantity Quantity, description Description) {
	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductCreated{
		Name:        name,
		UserID:      userID,
		Status:      StatusPending,
		Category:    category,
		Price:       price,
		Quantity:    quantity,
		Description: description,
	}))
}

// UpdateName обновляет название товара и порождает событие обновления.
func (p *Product) UpdateName(name Name) error {
	if p.name == name {
		return ErrProductNameNotChanged
	}

	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductUpdated{
		Name: name,
	}))

	return nil
}

// Update применяет расширенное обновление товара.
func (p *Product) Update(name Name, newCategory *Category, newPrice *Price, newQuantity *Quantity, newDescription *Description) error {
	if p.name == name && newCategory == nil && newPrice == nil && newQuantity == nil && newDescription == nil {
		return ErrProductNameNotChanged
	}

	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductUpdated{
		Name:        name,
		Category:    newCategory,
		Price:       newPrice,
		Quantity:    newQuantity,
		Description: newDescription,
	}))

	return nil
}

// Approve одобряет товар модератором с указанной причиной и порождает событие одобрения.
func (p *Product) Approve(moderatorID UserID, reason ApproveReason) error {
	if moderatorID == p.userID {
		return ErrSelfModeration
	}
	if p.status == StatusApproved {
		return ErrProductAlreadyApproved
	}
	if p.rejectionReason == RejectionReasonAuto {
		return ErrProductCannotBeApproved
	}

	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductApproved{
		ModeratorID: moderatorID,
		Name:        p.name,
		Reason:      reason,
	}))

	return nil
}

// Reject отклоняет товар модератором с указанной причиной и порождает событие отклонения.
func (p *Product) Reject(moderatorID UserID, reason RejectionReason) error {
	if p.status == StatusRejected {
		return ErrProductAlreadyRejected
	}

	if reason != RejectionReasonModerator {
		if p.rejections > 0 {
			if err := ValidateSecondRejectionReason(reason); err != nil {
				return err
			}
		} else if err := ValidateRejectionReason(reason); err != nil {
			return err
		}
	}

	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductRejected{
		ModeratorID: moderatorID,
		Name:        p.name,
		Reason:      reason,
	}))

	return nil
}

// AutoReject автоматически отклоняет товар из-за мошеннических ключевых слов.
func (p *Product) AutoReject() {
	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductRejected{
		Name:   p.name,
		Reason: RejectionReasonAuto,
	}))
}

// IsAutoRejectable возвращает true, если описание содержит мошеннические ключевые слова.
func IsAutoRejectable(description Description) bool {
	lower := strings.ToLower(string(description))

	return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

// ApproveAuto автоматически одобряет товар и порождает событие авто-одобрения.
func (p *Product) ApproveAuto() {
	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductAutoApproved{
		Name:   p.name,
		Reason: ApproveReasonAuto,
	}))
}

// IsAutoApprovable возвращает true, если товар с данным названием и ценой одобряется автоматически.
func IsAutoApprovable(name Name, price Price) bool {
	if price.Value() > maxAutoApprovePrice {
		return false
	}

	switch name.String() {
	case "Кот", "Собака":
		return true
	default:
		return false
	}
}

// maxAutoApprovePrice — максимальная цена для автоматического одобрения.
const maxAutoApprovePrice = 5000

// priceChangeRatioLimit — порог изменения цены, при котором товар возвращается на модерацию.
const priceChangeRatioLimit = 0.30

func isPriceChangeOver30(oldPrice uint64, newPrice uint64) bool {
	old := float64(oldPrice)
	diff := float64(newPrice) - old
	if diff < 0 {
		diff = -diff
	}

	return diff/old > priceChangeRatioLimit
}

// Delete удаляет товар и порождает событие удаления.
func (p *Product) Delete(reason string) error {
	if p.status == StatusDeleted {
		return ErrProductAlreadyDeleted
	}
	if p.status == StatusBlocked {
		return ErrProductBlocked
	}

	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductDeleted{
		Name:   p.name,
		Reason: reason,
	}))

	return nil
}

// Restore восстанавливает удалённый товар и порождает событие восстановления.
func (p *Product) Restore() {
	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductRestored{
		Name: p.name,
	}))
}

// UpdatePrice обновляет цену товара и порождает событие изменения цены.
func (p *Product) UpdatePrice(price Price) {
	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductPriceChanged{
		Name:  p.name,
		Price: price,
	}))
}

// UpdateQuantity обновляет количество товара и порождает событие изменения количества.
func (p *Product) UpdateQuantity(quantity Quantity) {
	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductQuantityChanged{
		Name:     p.name,
		Quantity: quantity,
	}))
}

// Block блокирует товар и порождает событие блокировки.
func (p *Product) Block(moderatorID UserID, reason string) error {
	if p.status == StatusDeleted {
		return ErrProductAlreadyDeleted
	}

	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductBlocked{
		Name:        p.name,
		ModeratorID: moderatorID,
		Reason:      reason,
	}))

	return nil
}

// Unblock разблокирует товар и порождает событие разблокировки.
func (p *Product) Unblock(moderatorID UserID) {
	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductUnblocked{
		Name:        p.name,
		ModeratorID: moderatorID,
	}))
}

func (p *Product) ID() ProductID {
	return p.id
}

func (p *Product) Name() Name {
	return p.name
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

func (p *Product) Description() Description {
	return p.description
}

func (p *Product) UserID() UserID {
	return p.userID
}

func (p *Product) Status() Status {
	return p.status
}

func (p *Product) ApproveReason() ApproveReason {
	return p.approveReason
}

func (p *Product) RejectionReason() RejectionReason {
	return p.rejectionReason
}

func (p *Product) Version() version.Version {
	return p.version
}

func (p *Product) EventList() []businessevents.Event {
	return p.events
}

func (p *Product) CleanEventList() {
	p.events = nil
}

func (p *Product) AddAndApplyEvent(event businessevents.Event) {
	switch payload := event.Payload().(type) {
	case EventProductCreated:
		p.name = payload.Name
		p.userID = payload.UserID
		p.status = payload.Status
		p.category = payload.Category
		p.price = payload.Price
		p.quantity = payload.Quantity
		p.description = payload.Description
	case EventProductUpdated:
		p.name = payload.Name
		if payload.Category != nil {
			p.category = *payload.Category
		}
		if payload.Price != nil {
			p.price = *payload.Price
		}
		if payload.Quantity != nil {
			p.quantity = *payload.Quantity
		}
		if payload.Description != nil {
			p.description = *payload.Description
		}
		switch p.status {
		case StatusApproved:
			p.status = StatusPending
			p.approveReason = ""
		case StatusRejected:
			p.status = StatusPending
			p.rejectionReason = ""
		}
	case EventProductApproved:
		p.status = StatusApproved
		p.approveReason = payload.Reason
	case EventProductRejected:
		p.status = StatusRejected
		p.rejectionReason = payload.Reason
		p.rejections++
	case EventProductAutoApproved:
		p.status = StatusApproved
		p.approveReason = payload.Reason
	case EventProductDeleted:
		p.status = StatusDeleted
	case EventProductRestored:
		p.status = StatusPending
	case EventProductPriceChanged:
		oldPrice := p.price.Value()
		p.price = payload.Price
		if oldPrice > 0 && isPriceChangeOver30(oldPrice, payload.Price.Value()) {
			switch p.status {
			case StatusApproved:
				p.status = StatusPending
				p.approveReason = ""
			case StatusRejected:
				p.status = StatusPending
				p.rejectionReason = ""
			}
		}
	case EventProductQuantityChanged:
		p.quantity = payload.Quantity
	case EventProductBlocked:
		p.status = StatusBlocked
	case EventProductUnblocked:
		p.status = StatusPending
	}
	p.version = event.Version()
	p.events = append(p.events, event)
}
