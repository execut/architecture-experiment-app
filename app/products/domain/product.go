package domain

import (
	"errors"
	"strings"
	"unicode"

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
	ErrProductPriceRequired   = errors.New("product price is required")
	ErrProductQuantityRequired = errors.New("product quantity is required")
	ErrProductNameTooLong      = errors.New("product name too long")
	ErrProductNameInvalidChars = errors.New("product name contains invalid characters")
	ErrProductPriceExceeded    = errors.New("product price exceeds maximum")
	ErrSelfModeration          = errors.New("cannot moderate own product")
	ErrRejectReasonTooShort    = errors.New("reject reason must be at least 10 characters")
	ErrSecondRejectReasonTooShort = errors.New("reject reason must be at least 50 characters for repeated rejection")
	ErrProductBlocked          = errors.New("product blocked")
	ErrProductCannotBeApproved = errors.New("product cannot be approved")
)

const (
	statusPending  = "pending"
	statusApproved = "approved"
	statusRejected = "rejected"
	statusDeleted  = "deleted"
	statusBlocked  = "blocked"

	approveReasonModerator = "Moderator"
	approveReasonAuto      = "Auto"

	rejectionReasonModerator = "Moderator"
	rejectionReasonAuto      = "Auto"

	autoApproveCat = "Кот"
	autoApproveDog = "Собака"

	maxPrice           = 10_000_000
	minRejectReasonLen = 10
	minSecondRejectReasonLen = 50
	maxAutoApprovePrice = 5000

	initialVersion = 1
)

var forbiddenKeywords = []string{"бесплатно", "гарантия 100%"}

// Product — агрегат товара.
type Product struct {
	id                string
	userID            string
	name              string
	category          string
	description       string
	price             uint64
	quantity          uint64
	lowStockThreshold uint64
	status            string
	approveReason     string
	rejectionReason   string
	idempotencyKey    string
	createdAt         string
	updatedAt         string
	version           int
	events            []Event
}

func NewProduct(id string, userID string, name string, category string, price uint64, quantity uint64, lowStockThreshold uint64, description string, requirePriceQuantity bool, idempotencyKey string) (*Product, error) {
	if err := validateID(id); err != nil {
		return nil, ErrInvalidProductID
	}

	if err := validateID(userID); err != nil {
		return nil, ErrInvalidUserID
	}

	name = normalizeName(name)
	if name == "" {
		return nil, ErrProductNameRequired
	}

	if err := validateName(name); err != nil {
		return nil, err
	}

	if price > maxPrice {
		return nil, ErrProductPriceExceeded
	}

	if requirePriceQuantity {
		if price == 0 {
			return nil, ErrProductPriceRequired
		}

		if quantity == 0 {
			return nil, ErrProductQuantityRequired
		}
	}

	p := &Product{
		id:                id,
		userID:            userID,
		name:              name,
		category:          category,
		description:       description,
		price:             price,
		quantity:          quantity,
		lowStockThreshold: lowStockThreshold,
		status:            statusPending,
		idempotencyKey:    idempotencyKey,
		version:           initialVersion,
	}

	p.recordEvent(Event{Type: EventProductCreated, Name: name})

	return p, nil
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

func (p *Product) CreatedAt() string {
	return p.createdAt
}

func (p *Product) UpdatedAt() string {
	return p.updatedAt
}

func (p *Product) IdempotencyKey() string {
	return p.idempotencyKey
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

func (p *Product) EventList() []Event {
	return p.events
}

func (p *Product) CleanEventList() {
	p.events = nil
}

// AutoApproveIfMatches — автоматически одобряет товар, если название подходит под правило и цена не слишком высока.
func (p *Product) AutoApproveIfMatches() {
	if p.name != autoApproveCat && p.name != autoApproveDog {
		return
	}

	if p.price > maxAutoApprovePrice {
		return
	}

	p.status = statusApproved
	p.approveReason = approveReasonAuto
	p.version++
	p.recordEvent(Event{Type: EventProductAutoApproved, Name: p.name, ApproveReason: p.approveReason})
}

func (p *Product) recordEvent(event Event) {
	p.events = append(p.events, event)
}

// MarkDeleted — помечает товар удалённым с указанием причины.
func (p *Product) MarkDeleted(reason string) error {
	if p.status == statusDeleted {
		return ErrProductAlreadyDeleted
	}

	if p.status == statusBlocked {
		return ErrProductBlocked
	}

	p.status = statusDeleted
	p.version++
	p.recordEvent(Event{Type: EventProductDeleted, Name: p.name, Reason: reason})

	return nil
}

// Restore — восстанавливает удалённый товар в статус ожидания модерации.
func (p *Product) Restore() error {
	p.status = statusPending
	p.approveReason = ""
	p.rejectionReason = ""
	p.version++
	p.recordEvent(Event{Type: EventProductRestored, Name: p.name})

	return nil
}

// ChangePrice — изменяет цену товара; при скачке более чем на 30% товар уходит на модерацию.
func (p *Product) ChangePrice(newPrice uint64) error {
	if newPrice > maxPrice {
		return ErrProductPriceExceeded
	}

	oldPrice := p.price
	p.price = newPrice
	p.version++
	p.recordEvent(Event{Type: EventProductPriceChanged, Price: newPrice})

	if oldPrice > 0 && isLargePriceChange(oldPrice, newPrice) {
		p.status = statusPending
		p.approveReason = ""
		p.rejectionReason = ""
	}

	return nil
}

func isLargePriceChange(oldPrice uint64, newPrice uint64) bool {
	diff := float64(newPrice) - float64(oldPrice)
	if diff < 0 {
		diff = -diff
	}

	return diff/float64(oldPrice) > 0.3
}

// ChangeQuantity — изменяет количество товара на складе.
func (p *Product) ChangeQuantity(newQuantity uint64) error {
	p.quantity = newQuantity
	p.version++
	p.recordEvent(Event{Type: EventProductQuantityChanged, Quantity: newQuantity})

	return nil
}

// Block — блокирует товар модератором с указанием причины.
func (p *Product) Block(moderatorID string, reason string) error {
	if p.status == statusDeleted {
		return ErrProductAlreadyDeleted
	}

	if err := validateID(moderatorID); err != nil {
		return ErrInvalidUserID
	}

	p.status = statusBlocked
	p.version++
	p.recordEvent(Event{Type: EventProductBlocked, Name: p.name, Reason: reason})

	return nil
}

// Unblock — разблокирует товар, возвращая его в статус ожидания модерации.
func (p *Product) Unblock(moderatorID string) error {
	if err := validateID(moderatorID); err != nil {
		return ErrInvalidUserID
	}

	p.status = statusPending
	p.version++
	p.recordEvent(Event{Type: EventProductUnblocked, Name: p.name})

	return nil
}

func (p *Product) Version() int {
	return p.version
}

// ChangeName — изменяет название товара с инкрементом версии (optimistic locking).
func (p *Product) ChangeName(newName string) error {
	return p.ApplyUpdate(newName, nil, nil, nil, nil)
}

// ApplyUpdate — применяет расширенное обновление товара (название и опциональные поля).
func (p *Product) ApplyUpdate(name string, category *string, price *uint64, quantity *uint64, description *string) error {
	changed := false

	normalizedName := normalizeName(name)
	if normalizedName != p.name {
		if err := validateName(normalizedName); err != nil {
			return err
		}

		p.name = normalizedName
		changed = true
	}

	if category != nil && *category != p.category {
		p.category = *category
		changed = true
	}

	if price != nil && *price != p.price {
		if *price > maxPrice {
			return ErrProductPriceExceeded
		}

		p.price = *price
		changed = true
	}

	if quantity != nil && *quantity != p.quantity {
		p.quantity = *quantity
		changed = true
	}

	if description != nil && *description != p.description {
		p.description = *description
		changed = true
	}

	if !changed {
		return ErrProductNameNotChanged
	}

	if p.status == statusApproved || p.status == statusRejected {
		p.status = statusPending
		p.approveReason = ""
		p.rejectionReason = ""
	}

	p.version++

	if containsForbiddenKeyword(p.description) {
		p.status = statusRejected
		p.rejectionReason = rejectionReasonAuto
		p.recordEvent(Event{Type: EventProductRejected, Name: p.name, RejectionReason: p.rejectionReason})

		return nil
	}

	p.recordEvent(Event{Type: EventProductUpdated, Name: p.name})

	return nil
}

// AutoRejectIfSuspicious — автоматически отклоняет товар при запрещённых словах в описании.
func (p *Product) AutoRejectIfSuspicious() {
	if !containsForbiddenKeyword(p.description) {
		return
	}

	p.status = statusRejected
	p.rejectionReason = rejectionReasonAuto
	p.version++
	p.recordEvent(Event{Type: EventProductRejected, Name: p.name, RejectionReason: p.rejectionReason})
}

// Approve — одобряет товар модератором с указанной причиной (по умолчанию "Moderator").
func (p *Product) Approve(moderatorID string, reason string) error {
	if p.status == statusRejected && p.rejectionReason == rejectionReasonAuto {
		return ErrProductCannotBeApproved
	}

	if p.status == statusApproved {
		return ErrProductAlreadyApproved
	}

	if err := validateID(moderatorID); err != nil {
		return ErrInvalidUserID
	}

	if moderatorID == p.userID {
		return ErrSelfModeration
	}

	if reason == "" {
		reason = approveReasonModerator
	}

	p.status = statusApproved
	p.approveReason = reason
	p.version++
	p.recordEvent(Event{
		Type:          EventProductApproved,
		ModeratorID:   moderatorID,
		Name:          p.name,
		ApproveReason: p.approveReason,
	})

	return nil
}

// Reject — отклоняет товар модератором с указанной причиной (по умолчанию "Moderator").
func (p *Product) Reject(moderatorID string, reason string, isRepeat bool) error {
	if p.status == statusRejected {
		return ErrProductAlreadyRejected
	}

	if err := validateID(moderatorID); err != nil {
		return ErrInvalidUserID
	}

	if moderatorID == p.userID {
		return ErrSelfModeration
	}

	if reason == "" {
		reason = rejectionReasonModerator
	} else {
		minLen := minRejectReasonLen
		if isRepeat {
			minLen = minSecondRejectReasonLen
		}

		if len([]rune(reason)) < minLen {
			if isRepeat {
				return ErrSecondRejectReasonTooShort
			}

			return ErrRejectReasonTooShort
		}
	}

	p.status = statusRejected
	p.rejectionReason = reason
	p.version++
	p.recordEvent(Event{
		Type:            EventProductRejected,
		ModeratorID:     moderatorID,
		Name:            p.name,
		RejectionReason: p.rejectionReason,
	})

	return nil
}

// NewExistingProduct — восстановление агрегата из данных хранилища.
func NewExistingProduct(id string, userID string, name string, category string, description string, price uint64, quantity uint64, lowStockThreshold uint64, status string, approveReason string, rejectionReason string, version int, createdAt string, updatedAt string) (*Product, error) {
	if err := validateID(id); err != nil {
		return nil, ErrInvalidProductID
	}

	if err := validateID(userID); err != nil {
		return nil, ErrInvalidUserID
	}

	return &Product{
		id:                id,
		userID:            userID,
		name:              name,
		category:          category,
		description:       description,
		price:             price,
		quantity:          quantity,
		lowStockThreshold: lowStockThreshold,
		status:            status,
		approveReason:     approveReason,
		rejectionReason:   rejectionReason,
		createdAt:         createdAt,
		updatedAt:         updatedAt,
		version:           version,
	}, nil
}

func validateID(id string) error {
	_, err := uuid.Parse(id)

	return err
}

// normalizeName — убирает лишние пробелы в названии: обрезает по краям и схлопывает внутренние.
func normalizeName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

// containsForbiddenKeyword — проверяет наличие запрещённых ключевых слов в описании.
func containsForbiddenKeyword(description string) bool {
	lower := strings.ToLower(description)
	for _, keyword := range forbiddenKeywords {
		if strings.Contains(lower, keyword) {
			return true
		}
	}

	return false
}

// validateName — проверяет длину и допустимые символы названия.
func validateName(name string) error {
	if len([]rune(name)) > 200 {
		return ErrProductNameTooLong
	}

	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_' || r == '.' || r == '\'' {
			continue
		}

		return ErrProductNameInvalidChars
	}

	return nil
}
