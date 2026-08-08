package domain

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrInvalidProductID           = errors.New("invalid product id")
	ErrInvalidUserID              = errors.New("invalid user id")
	ErrProductNameRequired        = errors.New("product name is required")
	ErrProductAlreadyExists       = errors.New("product already exists")
	ErrProductNotFound            = errors.New("product not found")
	ErrProductNameNotChanged      = errors.New("product name has not changed")
	ErrProductAlreadyChanged      = errors.New("product already changed by other request")
	ErrProductAlreadyApproved     = errors.New("product already approved")
	ErrProductAlreadyRejected     = errors.New("product already rejected")
	ErrProductAlreadyDeleted      = errors.New("product already deleted")
	ErrProductNotDeleted          = errors.New("product not deleted")
	ErrProductNotBlocked          = errors.New("product not blocked")
	ErrProductBlocked             = errors.New("product blocked")
	ErrProductPriceRequired       = errors.New("product price is required")
	ErrProductQuantityRequired    = errors.New("product quantity is required")
	ErrProductNameTooLong         = errors.New("product name too long")
	ErrProductPriceExceeded       = errors.New("product price exceeds maximum")
	ErrSelfModeration             = errors.New("cannot moderate own product")
	ErrRejectReasonTooShort       = errors.New("reject reason must be at least 10 characters")
	ErrSecondRejectReasonTooShort = errors.New("reject reason must be at least 50 characters for repeated rejection")
	ErrProductCannotBeApproved    = errors.New("product cannot be approved")
)

const (
	AutoApprovedNameCat = "Кот"
	AutoApprovedNameDog = "Собака"

	MaxProductPrice = 10_000_000
)

// Product — агрегат товара.
type Product struct {
	id              string
	userID          string
	name            string
	category        string
	description     string
	price           uint64
	quantity        uint64
	lowStock        uint64
	status          string
	approveReason   string
	rejectionReason string
	version         int
	createdAt       string
	updatedAt       string
	idempotencyKey  string
}

// normalizeName убирает лишние пробелы в названии.
func normalizeName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

func NewProduct(id, userID, name, category, description string, price, quantity, lowStock uint64, requirePriceQuantity bool, idempotencyKey string) (*Product, error) {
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

	if requirePriceQuantity {
		if price == 0 {
			return nil, ErrProductPriceRequired
		}

		if quantity == 0 {
			return nil, ErrProductQuantityRequired
		}
	}

	return &Product{
		id:             id,
		userID:         userID,
		name:           name,
		category:       category,
		description:    description,
		price:          price,
		quantity:       quantity,
		lowStock:       lowStock,
		status:         "pending",
		version:        1,
		idempotencyKey: idempotencyKey,
	}, nil
}

func (p *Product) ID() string {
	return p.id
}

func (p *Product) UserID() string {
	return p.userID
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

func (p *Product) Status() string {
	return p.status
}

func (p *Product) ApproveReason() string {
	return p.approveReason
}

func (p *Product) RejectionReason() string {
	return p.rejectionReason
}

func (p *Product) Version() int {
	return p.version
}

func (p *Product) CreatedAt() string {
	return p.createdAt
}

func (p *Product) UpdatedAt() string {
	return p.updatedAt
}

func (p *Product) IdempotencyKey() string {
	return p.idempotencyKey
}

// ApplyUpdate обновляет название, описание, категорию и цену одним вызовом.
func (p *Product) ApplyUpdate(name string, newCategory *string, newPrice, newQuantity *uint64, newDescription *string) error {
	normalized := normalizeName(name)
	nameChanged := p.name != normalized
	hasOtherFields := newCategory != nil || newPrice != nil || newQuantity != nil || newDescription != nil

	if !nameChanged && !hasOtherFields {
		return ErrProductNameNotChanged
	}

	if normalized == "" {
		return ErrProductNameRequired
	}

	if nameChanged {
		p.name = normalized

		if p.status == "approved" {
			p.status = "pending"
			p.approveReason = ""
		}

		if p.status == "rejected" {
			p.status = "pending"
			p.rejectionReason = ""
		}
	}

	if newCategory != nil {
		p.category = *newCategory
	}

	if newPrice != nil {
		if *newPrice > MaxProductPrice {
			return ErrProductPriceExceeded
		}

		p.price = *newPrice
	}

	if newQuantity != nil {
		p.quantity = *newQuantity
	}

	if newDescription != nil {
		p.description = *newDescription
	}

	if IsFraudulentDescription(p.description) {
		p.status = "rejected"
		p.rejectionReason = RejectionReasonAuto
	}

	p.version++

	return nil
}

// Approve одобряет товар модератором.
func (p *Product) Approve(moderatorID, reason string) error {
	if moderatorID == p.userID {
		return ErrSelfModeration
	}

	if p.status == "rejected" && p.rejectionReason == RejectionReasonAuto {
		return ErrProductCannotBeApproved
	}

	if p.status == "approved" {
		return ErrProductAlreadyApproved
	}

	if reason == "" {
		reason = ApproveReasonModerator
	}

	p.status = "approved"
	p.approveReason = reason
	p.version++

	return nil
}

// Reject отклоняет товар модератором.
func (p *Product) Reject(moderatorID, reason string, previousRejections int) error {
	if p.status == "rejected" {
		return ErrProductAlreadyRejected
	}

	if reason == "" {
		reason = RejectionReasonModerator
	} else if previousRejections > 0 {
		if len(reason) < 50 {
			return ErrSecondRejectReasonTooShort
		}
	} else if len(reason) < 10 {
		return ErrRejectReasonTooShort
	}

	p.status = "rejected"
	p.rejectionReason = reason
	p.version++

	return nil
}

// IsAutoApprovedName проверяет, требует ли название автоматического одобрения.
func IsAutoApprovedName(name string) bool {
	return name == AutoApprovedNameCat || name == AutoApprovedNameDog
}

// ShouldAutoApprove определяет, подлежит ли товар автоматическому одобрению.
func (p *Product) ShouldAutoApprove() bool {
	return IsAutoApprovedName(p.name) && p.price <= 5000
}

// IsFraudulentDescription проверяет описание на ключевые слова мошенничества.
func IsFraudulentDescription(description string) bool {
	lower := strings.ToLower(description)

	return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

// AutoRejectIfFraudulent отклоняет товар, если описание содержит ключевые слова.
func (p *Product) AutoRejectIfFraudulent() {
	if IsFraudulentDescription(p.description) {
		p.status = "rejected"
		p.rejectionReason = RejectionReasonAuto
	}
}

// AutoApprove автоматически одобряет товар.
func (p *Product) AutoApprove() {
	p.status = "approved"
	p.approveReason = ApproveReasonAuto
	p.version++
}

// ChangeQuantity изменяет количество товара на складе.
func (p *Product) ChangeQuantity(quantity uint64) error {
	p.quantity = quantity
	p.version++

	return nil
}

// ChangePrice изменяет цену товара. При изменении более чем на 30% товар
// возвращается на модерацию независимо от текущего статуса.
func (p *Product) ChangePrice(newPrice uint64) error {
	if newPrice > MaxProductPrice {
		return ErrProductPriceExceeded
	}

	if p.price > 0 && newPrice != p.price {
		change := uint64(0)
		if newPrice > p.price {
			change = newPrice - p.price
		} else {
			change = p.price - newPrice
		}

		if change > (p.price*30)/100 {
			p.status = "pending"
			p.approveReason = ""
			p.rejectionReason = ""
		}
	}

	p.price = newPrice
	p.version++

	return nil
}

// Block блокирует товар.
func (p *Product) Block() error {
	if p.status == "deleted" {
		return ErrProductAlreadyDeleted
	}

	p.status = "blocked"
	p.version++

	return nil
}

// Unblock разблокирует товар.
func (p *Product) Unblock() error {
	if p.status != "blocked" {
		return ErrProductNotBlocked
	}

	p.status = "pending"
	p.version++

	return nil
}

// Delete удаляет товар.
func (p *Product) Delete() error {
	if p.status == "deleted" {
		return ErrProductAlreadyDeleted
	}

	if p.status == "blocked" {
		return ErrProductBlocked
	}

	p.status = "deleted"
	p.version++

	return nil
}

// Restore восстанавливает удалённый товар.
func (p *Product) Restore() error {
	if p.status != "deleted" {
		return ErrProductNotDeleted
	}

	p.status = "pending"
	p.version++

	return nil
}

// RestoreProduct восстанавливает товар из сохранённого состояния.
func RestoreProduct(id, userID, name, category, description string, price, quantity, lowStock uint64, status, approveReason, rejectionReason string, version int, createdAt, updatedAt string) (*Product, error) {
	return &Product{
		id:              id,
		userID:          userID,
		name:            name,
		category:        category,
		description:     description,
		price:           price,
		quantity:        quantity,
		lowStock:        lowStock,
		status:          status,
		approveReason:   approveReason,
		rejectionReason: rejectionReason,
		version:         version,
		createdAt:       createdAt,
		updatedAt:       updatedAt,
	}, nil
}
