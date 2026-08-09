package domain

import (
	"errors"
	"strings"

	"github.com/google/uuid"

	pkgdomain "architecture-bricks/pkg/optimistic-locking/business-events/domain"
)

var _ pkgdomain.Entity = (*Product)(nil)

// maxProductNameLength — максимальная длина названия товара.
const maxProductNameLength = 200

// maxProductPrice — максимальная цена товара.
const maxProductPrice = 10_000_000

// maxPriceChangePercent — максимальный процент изменения цены без повторной
// модерации.
const maxPriceChangePercent = 30

var (
	ErrInvalidProductID           = errors.New("invalid product id")
	ErrInvalidUserID              = errors.New("invalid user id")
	ErrProductNameRequired        = errors.New("product name is required")
	ErrProductNameNotChanged      = errors.New("product name has not changed")
	ErrProductAlreadyExists       = errors.New("product already exists")
	ErrProductNotFound            = errors.New("product not found")
	ErrProductAlreadyChanged      = errors.New("product already changed by other request")
	ErrProductAlreadyApproved     = errors.New("product already approved")
	ErrProductAlreadyRejected     = errors.New("product already rejected")
	ErrProductAlreadyDeleted      = errors.New("product already deleted")
	ErrProductPriceRequired       = errors.New("product price is required")
	ErrProductQuantityRequired    = errors.New("product quantity is required")
	ErrProductNameTooLong         = errors.New("product name too long")
	ErrProductPriceExceeded       = errors.New("product price exceeds maximum")
	ErrSelfModeration             = errors.New("cannot moderate own product")
	ErrRejectReasonTooShort       = errors.New("reject reason must be at least 10 characters")
	ErrSecondRejectReasonTooShort = errors.New("reject reason must be at least 50 characters for repeated rejection")
	ErrProductBlocked             = errors.New("product blocked")
	ErrProductCannotBeApproved    = errors.New("product cannot be approved")
)

// minRejectReasonLength — минимальная длина причины первого отклонения.
const minRejectReasonLength = 10

// secondMinRejectReasonLength — минимальная длина причины повторного отклонения.
const secondMinRejectReasonLength = 50

// Product — агрегат товара. Создание и изменение состояния производится
// только через события (бизнес-события).
type Product struct {
	id              string
	name            string
	userID          string
	category        string
	description     string
	price           uint64
	quantity        uint64
	status          string
	approveReason   string
	rejectionReason string
	moderatorID     string
	reason          string
	idempotencyKey  string
	rejectCount     int
	createdAt       string
	updatedAt       string
	version         int64
	events          []pkgdomain.Event
}

// NewProduct создаёт агрегат по идентификатору. Валидация идентификатора
// выполняется здесь, чтобы гарантировать целостность агрегата.
func NewProduct(id string) (*Product, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrInvalidProductID
	}

	return &Product{id: id, version: 0}, nil
}

// Create создаёт товар: валидирует данные и порождает событие ProductCreated.
func (p *Product) Create(userID, name, category, description string, price, quantity uint64, requirePriceQuantity bool, idempotencyKey string) error {
	if _, err := uuid.Parse(userID); err != nil {
		return ErrInvalidUserID
	}
	if name == "" {
		return ErrProductNameRequired
	}
	if len(name) > maxProductNameLength {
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

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductCreated{
		UserID:         userID,
		Name:           name,
		Category:       category,
		Description:    description,
		Price:          price,
		Quantity:       quantity,
		IdempotencyKey: idempotencyKey,
	}))

	if containsFraudulentKeyword(description) {
		return p.autoReject()
	}

	return nil
}

// containsFraudulentKeyword проверяет, содержит ли описание мошеннические
// ключевые слова.
func containsFraudulentKeyword(description string) bool {
	lower := strings.ToLower(description)
	return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

// autoReject автоматически отклоняет товар.
func (p *Product) autoReject() error {
	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductRejected{
		Reason: "Auto",
	}))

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

func (p *Product) Description() string {
	return p.description
}

func (p *Product) Price() uint64 {
	return p.price
}

func (p *Product) Quantity() uint64 {
	return p.quantity
}

// UpdateName изменяет название товара. Если название не изменилось, возвращает
// бизнес-ошибку и не порождает событие.
func (p *Product) UpdateName(name string) error {
	if name == p.name {
		return ErrProductNameNotChanged
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductUpdated{
		Name:        name,
		Category:    p.category,
		Description: p.description,
		Price:       p.price,
		Quantity:    p.quantity,
	}))

	return nil
}

// Update расширенно обновляет товар: меняет название (если задано), а также
// опционально категорию, цену, количество и описание.
func (p *Product) Update(name string, category *string, price *uint64, quantity *uint64, description *string) error {
	newName := p.name
	if name != "" {
		newName = name
	}

	newCategory := p.category
	if category != nil {
		newCategory = *category
	}

	newPrice := p.price
	if price != nil {
		newPrice = *price
	}

	newQuantity := p.quantity
	if quantity != nil {
		newQuantity = *quantity
	}

	newDescription := p.description
	if description != nil {
		newDescription = *description
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductUpdated{
		Name:        newName,
		Category:    newCategory,
		Description: newDescription,
		Price:       newPrice,
		Quantity:    newQuantity,
	}))

	if containsFraudulentKeyword(newDescription) {
		return p.autoReject()
	}

	return nil
}

// UpdatePrice изменяет цену товара. Если цена изменяется более чем на 30%
// (в любую сторону), товар возвращается на модерацию.
func (p *Product) UpdatePrice(price uint64) error {
	if price > maxProductPrice {
		return ErrProductPriceExceeded
	}

	if p.price > 0 {
		var diff uint64
		if price > p.price {
			diff = price - p.price
		} else {
			diff = p.price - price
		}
		if diff*100 > p.price*maxPriceChangePercent {
			p.status = "pending"
			p.approveReason = ""
			p.rejectionReason = ""
		}
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductPriceChanged{
		Price: price,
	}))

	return nil
}

// UpdateQuantity изменяет количество товара на складе.
func (p *Product) UpdateQuantity(quantity uint64) error {
	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductQuantityChanged{
		Quantity: quantity,
	}))

	return nil
}

// Block блокирует товар. Если id модератора некорректен, возвращает ошибку.
func (p *Product) Block(moderatorID, reason string) error {
	if p.status == "deleted" {
		return ErrProductAlreadyDeleted
	}
	if _, err := uuid.Parse(moderatorID); err != nil {
		return ErrInvalidUserID
	}

	p.moderatorID = moderatorID
	p.reason = reason

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductBlocked{
		ModeratorID: moderatorID,
		Reason:      reason,
	}))

	return nil
}

// Unblock разблокирует товар, возвращая его в ожидание модерации.
func (p *Product) Unblock(moderatorID string) error {
	if _, err := uuid.Parse(moderatorID); err != nil {
		return ErrInvalidUserID
	}

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductUnblocked{
		ModeratorID: moderatorID,
	}))

	return nil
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

func (p *Product) CreatedAt() string {
	return p.createdAt
}

func (p *Product) UpdatedAt() string {
	return p.updatedAt
}

func (p *Product) Reason() string {
	return p.reason
}

func (p *Product) IdempotencyKey() string {
	return p.idempotencyKey
}

// SetRejectCount устанавливает количество предыдущих отклонений товара.
func (p *Product) SetRejectCount(count int) {
	p.rejectCount = count
}

func (p *Product) ModeratorID() string {
	return p.moderatorID
}

// AutoApprove автоматически одобряет товар.
func (p *Product) AutoApprove(reason string) error {
	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductAutoApproved{
		Reason: reason,
	}))

	return nil
}

// Delete удаляет товар.
func (p *Product) Delete(reason string) error {
	if p.status == "deleted" {
		return ErrProductAlreadyDeleted
	}
	if p.status == "blocked" {
		return ErrProductBlocked
	}

	p.reason = reason

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductDeleted{
		Reason: reason,
	}))

	return nil
}

// RestoreDeleted восстанавливает удалённый товар: возвращает его в ожидание
// модерации.
func (p *Product) RestoreDeleted() error {
	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductRestored{}))

	return nil
}

// Reject отклоняет товар модератором. Если id модератора некорректен,
// возвращает ошибку и не порождает событие.
func (p *Product) Reject(moderatorID, reason string) error {
	if p.status == "rejected" {
		return ErrProductAlreadyRejected
	}
	if reason == "" {
		reason = "Moderator"
	} else if p.rejectCount > 0 {
		if len(reason) < secondMinRejectReasonLength {
			return ErrSecondRejectReasonTooShort
		}
	} else if len(reason) < minRejectReasonLength {
		return ErrRejectReasonTooShort
	}
	if _, err := uuid.Parse(moderatorID); err != nil {
		return ErrInvalidUserID
	}

	p.moderatorID = moderatorID
	p.rejectCount++

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductRejected{
		ModeratorID: moderatorID,
		Reason:      reason,
	}))

	return nil
}

// Approve одобряет товар модератором. Если id модератора некорректен,
// возвращает ошибку и не порождает событие.
func (p *Product) Approve(moderatorID, reason string) error {
	if p.status == "approved" {
		return ErrProductAlreadyApproved
	}
	if p.status == "rejected" && p.rejectionReason == "Auto" {
		return ErrProductCannotBeApproved
	}
	if p.userID == moderatorID {
		return ErrSelfModeration
	}
	if _, err := uuid.Parse(moderatorID); err != nil {
		return ErrInvalidUserID
	}

	p.moderatorID = moderatorID

	p.AddAndApplyEvent(pkgdomain.NewEvent(p.version+1, ProductApproved{
		ModeratorID: moderatorID,
		Reason:      reason,
	}))

	return nil
}

func (p *Product) Version() int64 {
	return p.version
}

// Restore восстанавливает состояние агрегата из строки БД при загрузке.
func (p *Product) Restore(name, userID, category, description string, price, quantity uint64, status, approveReason, rejectionReason, createdAt, updatedAt string, version int64) {
	p.name = name
	p.userID = userID
	p.category = category
	p.description = description
	p.price = price
	p.quantity = quantity
	p.status = status
	p.approveReason = approveReason
	p.rejectionReason = rejectionReason
	p.createdAt = createdAt
	p.updatedAt = updatedAt
	p.version = version
}

func (p *Product) EventList() []pkgdomain.Event {
	return p.events
}

func (p *Product) AddAndApplyEvent(event pkgdomain.Event) {
	p.version = event.Version()
	p.events = append(p.events, event)

	switch payload := event.Payload().(type) {
	case ProductCreated:
		p.userID = payload.UserID
		p.name = payload.Name
		p.category = payload.Category
		p.description = payload.Description
		p.price = payload.Price
		p.quantity = payload.Quantity
		p.idempotencyKey = payload.IdempotencyKey
	case ProductUpdated:
		p.name = payload.Name
		p.category = payload.Category
		p.description = payload.Description
		p.price = payload.Price
		p.quantity = payload.Quantity
		p.status = "pending"
		p.approveReason = ""
		p.rejectionReason = ""
	case ProductApproved:
		p.status = "approved"
		p.approveReason = payload.Reason
	case ProductRejected:
		p.status = "rejected"
		p.rejectionReason = payload.Reason
	case ProductAutoApproved:
		p.status = "approved"
		p.approveReason = payload.Reason
	case ProductDeleted:
		p.status = "deleted"
	case ProductRestored:
		p.status = "pending"
		p.approveReason = ""
		p.rejectionReason = ""
	case ProductPriceChanged:
		p.price = payload.Price
	case ProductQuantityChanged:
		p.quantity = payload.Quantity
	case ProductBlocked:
		p.status = "blocked"
	case ProductUnblocked:
		p.status = "pending"
		p.approveReason = ""
		p.rejectionReason = ""
	}
}

func (p *Product) CleanEventList() {
	p.events = nil
}
