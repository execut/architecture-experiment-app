package domain

import (
    "errors"
    "strings"

    events "architecture-bricks/pkg/optimistic-locking/business-events/domain"

    "github.com/google/uuid"
)

const (
    autoApproveNameCat = "Кот"
    autoApproveNameDog = "Собака"

    maxNameLength = 200
    maxPrice      = 10_000_000

    minRejectReasonLength = 10
    autoApproveMaxPrice   = 5000

    minSecondRejectReasonLength = 50
)

var fraudKeywords = []string{"бесплатно", "гарантия"}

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
    ErrProductNameTooLong     = errors.New("product name too long")
    ErrProductPriceExceeded   = errors.New("product price exceeds maximum")
    ErrSelfModeration         = errors.New("cannot moderate own product")
    ErrRejectReasonTooShort   = errors.New("reject reason must be at least 10 characters")
    ErrProductBlocked         = errors.New("product blocked")
    ErrSecondRejectReasonTooShort = errors.New("reject reason must be at least 50 characters for repeated rejection")
    ErrProductCannotBeApproved = errors.New("product cannot be approved")
)

var _ events.Entity = (*Product)(nil)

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

// Product — агрегат товара.
type Product struct {
    id              string
    userID          string
    name            string
    category        string
    description     string
    price           uint64
    quantity        uint64
    lowStockThreshold uint64
    idempotencyKey  string
    status          ProductStatus
    approveReason   ProductApproveReason
    rejectionReason ProductRejectionReason
    version         int64
    loadedVersion   int64
    wasRejected     bool
    autoRejected    bool
    events          []events.Event
    exists          bool
}

// NewProduct создаёт агрегат по идентификатору. Идентификатор обязан быть UUID.
func NewProduct(id string) (*Product, error) {
    if _, err := uuid.Parse(id); err != nil {
        return nil, ErrInvalidProductID
    }

    return &Product{id: id, version: 0}, nil
}

// Create создаёт товар с указанием пользователя, названия, категории, цены, количества и порога остатков.
// При requirePriceQuantity=true цена и количество обязаны быть больше нуля.
// Товары с названием «Кот» или «Собака» автоматически одобряются с причиной "Auto".
func (p *Product) Create(userID, name, category, description string, price, quantity, lowStockThreshold uint64, requirePriceQuantity bool, idempotencyKey string) error {
    if _, err := uuid.Parse(userID); err != nil {
        return ErrInvalidUserID
    }

    name = normalizeName(name)

    if name == "" {
        return ErrProductNameRequired
    }

    if len(name) > maxNameLength {
        return ErrProductNameTooLong
    }

    if requirePriceQuantity && price == 0 {
        return ErrProductPriceRequired
    }
    if requirePriceQuantity && quantity == 0 {
        return ErrProductQuantityRequired
    }

    if price > maxPrice {
        return ErrProductPriceExceeded
    }

    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductCreated{
        UserID:            userID,
        Name:              name,
        Category:          category,
        Description:       description,
        Price:             price,
        Quantity:          quantity,
        LowStockThreshold: lowStockThreshold,
        IdempotencyKey:    idempotencyKey,
    }))

    if (name == autoApproveNameCat || name == autoApproveNameDog) && price <= autoApproveMaxPrice {
        p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductAutoApproved{Name: name}))
    }

    if hasFraudKeyword(description) {
        p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductAutoRejected{Description: description}))
    }

    return nil
}

// UpdateName обновляет название товара. Если название не изменилось, возвращает ошибку.
func (p *Product) UpdateName(name string) error {
    name = normalizeName(name)

    if name == "" {
        return ErrProductNameRequired
    }

    if len(name) > maxNameLength {
        return ErrProductNameTooLong
    }

    if name == p.name {
        return ErrProductNameNotChanged
    }

    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductUpdated{Name: name}))

    return nil
}

// UpdatePrice обновляет цену товара. Цена не должна превышать максимально допустимую.
// При изменении цены более чем на 30% товар отправляется на модерацию.
func (p *Product) UpdatePrice(price uint64) error {
    if price > maxPrice {
        return ErrProductPriceExceeded
    }

    requiresModeration := p.price > 0 && (price > p.price*130/100 || price < p.price*70/100)

    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductPriceChanged{
        Price:              price,
        RequiresModeration: requiresModeration,
    }))

    return nil
}

// UpdateQuantity обновляет количество товара на складе.
func (p *Product) UpdateQuantity(quantity uint64) {
    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductQuantityChanged{Quantity: quantity}))
}

// UpdateCategory обновляет категорию товара.
func (p *Product) UpdateCategory(category string) {
    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductCategoryChanged{Category: category}))
}

// UpdateDescription обновляет описание товара. Описание с ключевыми словами автоотклоняется.
func (p *Product) UpdateDescription(description string) {
    if hasFraudKeyword(description) {
        p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductAutoRejected{Description: description}))
        return
    }

    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductDescriptionChanged{Description: description}))
}

// hasFraudKeyword определяет, содержит ли описание запрещённые ключевые слова (регистронезависимо).
func hasFraudKeyword(description string) bool {
    lower := strings.ToLower(description)
    for _, keyword := range fraudKeywords {
        if strings.Contains(lower, keyword) {
            return true
        }
    }

    return false
}

// normalizeName убирает лишние пробелы: обрезает по краям и схлопывает внутренние.
func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

// Approve одобряет товар модератором. Повторное одобрение уже одобренного товара запрещено.
// Если причина не указана, используется значение по умолчанию "Moderator".
func (p *Product) Approve(moderatorID, reason string) error {
    if p.status == ProductStatusApproved {
        return ErrProductAlreadyApproved
    }

    if p.autoRejected {
        return ErrProductCannotBeApproved
    }

    if moderatorID == p.userID {
        return ErrSelfModeration
    }

    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductApproved{
        ModeratorID: moderatorID,
        Name:        p.name,
        Reason:      reason,
    }))

    return nil
}

// Reject отклоняет товар модератором. Повторное отклонение уже отклонённого товара запрещено.
// Если причина не указана, используется значение по умолчанию "Moderator".
func (p *Product) Reject(moderatorID, reason string) error {
    if p.status == ProductStatusRejected {
        return ErrProductAlreadyRejected
    }

    if reason != "" && len(reason) < minRejectReasonLength {
        return ErrRejectReasonTooShort
    }

    if p.wasRejected && reason != "" && len(reason) < minSecondRejectReasonLength {
        return ErrSecondRejectReasonTooShort
    }

    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductRejected{
        ModeratorID: moderatorID,
        Name:        p.name,
        Reason:      reason,
    }))

    return nil
}

// Delete удаляет товар из каталога. Повторное удаление уже удалённого товара запрещено.
func (p *Product) Delete(userID, reason string) error {
    if p.status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }

    if p.status == ProductStatusBlocked {
        return ErrProductBlocked
    }

    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductDeleted{UserID: userID, Reason: reason}))

    return nil
}

// Restore восстанавливает удалённый товар в работу.
func (p *Product) Restore(userID string) {
    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductRestored{UserID: userID}))
}

// Block блокирует товар, временно скрывая его из каталога. Нельзя блокировать удалённый товар.
func (p *Product) Block(moderatorID, reason string) error {
    if p.status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }

    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductBlocked{ModeratorID: moderatorID, Reason: reason}))

    return nil
}

// Unblock разблокирует товар, возвращая его в каталог.
func (p *Product) Unblock(moderatorID string) {
    p.AddAndApplyEvent(events.NewEvent(p.version+1, EventProductUnblocked{ModeratorID: moderatorID}))
}

func (p *Product) EventList() []events.Event {
    return p.events
}

func (p *Product) AddAndApplyEvent(event events.Event) {
    switch payload := event.Payload().(type) {
    case EventProductCreated:
        p.userID = payload.UserID
        p.name = payload.Name
        p.category = payload.Category
        p.description = payload.Description
        p.price = payload.Price
        p.quantity = payload.Quantity
        p.lowStockThreshold = payload.LowStockThreshold
        p.idempotencyKey = payload.IdempotencyKey
        p.status = ProductStatusPending
    case EventProductUpdated:
        p.name = payload.Name
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
    case EventProductPriceChanged:
        p.price = payload.Price
        if payload.RequiresModeration {
            p.status = ProductStatusPending
            p.approveReason = ""
            p.rejectionReason = ""
        }
    case EventProductQuantityChanged:
        p.quantity = payload.Quantity
    case EventProductCategoryChanged:
        p.category = payload.Category
    case EventProductDescriptionChanged:
        p.description = payload.Description
    case EventProductApproved:
        p.status = ProductStatusApproved
        if payload.Reason == "" {
            p.approveReason = ProductApproveReasonModerator
        } else {
            p.approveReason = ProductApproveReason(payload.Reason)
        }
    case EventProductRejected:
        p.status = ProductStatusRejected
        p.wasRejected = true
        if payload.Reason == "" {
            p.rejectionReason = ProductRejectionReasonModerator
        } else {
            p.rejectionReason = ProductRejectionReason(payload.Reason)
        }
    case EventProductAutoApproved:
        p.status = ProductStatusApproved
        p.approveReason = ProductApproveReasonAuto
    case EventProductAutoRejected:
        p.status = ProductStatusRejected
        p.rejectionReason = ProductRejectionReasonAuto
        p.autoRejected = true
    case EventProductDeleted:
        p.status = ProductStatusDeleted
    case EventProductRestored:
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
    case EventProductBlocked:
        p.status = ProductStatusBlocked
    case EventProductUnblocked:
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
    }

    p.version = event.Version()
    p.events = append(p.events, event)
}

func (p *Product) CleanEventList() {
    p.events = nil
}

// MarkExists отмечает, что агрегат уже сохранён в хранилище (загружен из него).
func (p *Product) MarkExists() {
    p.exists = true
    p.loadedVersion = p.version
}

func (p *Product) Exists() bool {
    return p.exists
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
    return p.lowStockThreshold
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

func (p *Product) Version() int64 {
    return p.version
}

func (p *Product) LoadedVersion() int64 {
    return p.loadedVersion
}
