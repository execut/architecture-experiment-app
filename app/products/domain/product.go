package domain

import (
    "errors"
    "strings"
    "unicode/utf8"

    eventsdomain "architecture-bricks/pkg/optimistic-locking/business-events/domain"

    "github.com/google/uuid"
)

var (
    ErrInvalidProductID    = errors.New("invalid product id")
    ErrInvalidUserID       = errors.New("invalid user id")
    ErrProductNameRequired = errors.New("product name is required")
    ErrProductNotFound     = errors.New("product not found")
    ErrProductAlreadyExists = errors.New("product already exists")
    ErrProductNameNotChanged = errors.New("product name has not changed")
    ErrProductAlreadyChanged = errors.New("product already changed by other request")
    ErrProductAlreadyApproved = errors.New("product already approved")
    ErrProductAlreadyRejected = errors.New("product already rejected")
    ErrProductAlreadyDeleted  = errors.New("product already deleted")
    ErrProductNotDeleted      = errors.New("product not deleted")
    ErrProductPriceRequired   = errors.New("product price is required")
    ErrProductQuantityRequired = errors.New("product quantity is required")
    ErrProductNameTooLong     = errors.New("product name too long")
    ErrProductPriceExceeded   = errors.New("product price exceeds maximum")
    ErrSelfModeration         = errors.New("cannot moderate own product")
    ErrRejectReasonTooShort   = errors.New("reject reason must be at least 10 characters")
    ErrSecondRejectReasonTooShort = errors.New("reject reason must be at least 50 characters for repeated rejection")
    ErrProductCannotBeApproved = errors.New("product cannot be approved")
    ErrProductBlocked         = errors.New("product blocked")
)

var _ eventsdomain.Entity = (*Product)(nil)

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

// autoApprovableNames — названия, при создании которых товар автоматически одобряется.
var autoApprovableNames = map[string]struct{}{
    "Кот":    {},
    "Собака": {},
}

// maxProductPrice — максимально допустимая цена товара.
const maxProductPrice uint64 = 10_000_000

// maxAutoApprovePrice — максимальная цена для автоматического одобрения.
const maxAutoApprovePrice uint64 = 5000

type ProductRejectionReason string

const (
    ProductRejectionReasonModerator ProductRejectionReason = "Moderator"
    ProductRejectionReasonAuto      ProductRejectionReason = "Auto"
)

// fraudKeywords — ключевые слова в описании, при наличии которых товар
// автоматически отклоняется без возможности ручного одобрения.
var fraudKeywords = []string{
    "бесплатно",
    "гарантия 100%",
}

// Product — агрегат товара.
type Product struct {
    id             string
    userID         string
    name           string
    category       string
    price          uint64
    quantity       uint64
    description    string
    createdAt      string
    updatedAt      string
    previouslyRejected bool
    autoRejected   bool
    status         ProductStatus
    approveReason  ProductApproveReason
    rejectionReason ProductRejectionReason
    version        int64
    events         []eventsdomain.Event
}

// NewProduct создаёт агрегат только по идентификатору. Создание самого товара
// выполняется через метод Create.
func NewProduct(id string) *Product {
    return &Product{id: id}
}

// Create создаёт товар с указанными пользователем, названием, категорией, ценой и количеством.
func (p *Product) Create(userID, name, category, description, idempotencyKey string, price, quantity uint64, requirePriceQuantity bool) error {
    if _, err := uuid.Parse(p.id); err != nil {
        return ErrInvalidProductID
    }
    if _, err := uuid.Parse(userID); err != nil {
        return ErrInvalidUserID
    }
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

    p.AddAndApplyEvent(eventsdomain.NewEvent(1, ProductCreated{
        ID:             p.id,
        UserID:         userID,
        Name:           name,
        Category:       category,
        Description:    description,
        Price:          price,
        Quantity:       quantity,
        IdempotencyKey: idempotencyKey,
    }))

    if p.isFraudDescription() {
        p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductRejected{
            ID:     p.id,
            Name:   name,
            Reason: ProductRejectionReasonAuto,
        }))
    } else if p.isAutoApprovable() {
        p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductAutoApproved{
            ID:     p.id,
            Name:   name,
            Reason: ProductApproveReasonAuto,
        }))
    }

    return nil
}

// isFraudDescription возвращает true, если описание содержит мошеннические ключевые слова.
func (p *Product) isFraudDescription() bool {
    lower := strings.ToLower(p.description)
    for _, keyword := range fraudKeywords {
        if strings.Contains(lower, keyword) {
            return true
        }
    }

    return false
}

// isAutoApprovable возвращает true, если товар должен быть автоматически одобрен.
func (p *Product) isAutoApprovable() bool {
    if p.price > maxAutoApprovePrice {
        return false
    }

    _, ok := autoApprovableNames[p.name]

    return ok
}

// Update обновляет название и опционально категорию, цену, количество и описание товара.
func (p *Product) Update(userID, name string, category *string, price, quantity *uint64, description *string) error {
    name = normalizeName(name)
    changed := name != p.name

    event := ProductUpdated{
        ID:          p.id,
        UserID:      userID,
        Name:        name,
        Category:    p.category,
        Price:       p.price,
        Quantity:    p.quantity,
        Description: p.description,
    }
    if category != nil {
        event.Category = *category
        if *category != p.category {
            changed = true
        }
    }
    if price != nil {
        event.Price = *price
        if *price != p.price {
            changed = true
        }
    }
    if quantity != nil {
        event.Quantity = *quantity
        if *quantity != p.quantity {
            changed = true
        }
    }
    if description != nil {
        event.Description = *description
        if *description != p.description {
            changed = true
        }
    }

    if !changed {
        return ErrProductNameNotChanged
    }

    p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, event))

    if p.isFraudDescription() {
        p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductRejected{
            ID:     p.id,
            Name:   p.name,
            Reason: ProductRejectionReasonAuto,
        }))
    }

    return nil
}

// Approve одобряет товар модератором с указанной причиной.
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
    if reason == "" {
        reason = string(ProductApproveReasonModerator)
    }

    p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductApproved{
        ID:          p.id,
        ModeratorID: moderatorID,
        Name:        p.name,
        Reason:      ProductApproveReason(reason),
    }))

    return nil
}

// Reject отклоняет товар модератором с указанной причиной.
func (p *Product) Reject(moderatorID, reason string) error {
    if p.status == ProductStatusRejected {
        return ErrProductAlreadyRejected
    }
    if reason == "" {
        reason = string(ProductRejectionReasonModerator)
    } else if p.previouslyRejected && utf8.RuneCountInString(reason) < 50 {
        return ErrSecondRejectReasonTooShort
    } else if !p.previouslyRejected && utf8.RuneCountInString(reason) < 10 {
        return ErrRejectReasonTooShort
    }

    p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductRejected{
        ID:          p.id,
        ModeratorID: moderatorID,
        Name:        p.name,
        Reason:      ProductRejectionReason(reason),
    }))

    return nil
}

// normalizeName приводит название к нормальному виду: обрезает и схлопывает
// лишние пробелы между словами.
func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

// Delete помечает товар как удалённый.
func (p *Product) Delete(userID, reason string) error {
    if p.status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }
    if p.status == ProductStatusBlocked {
        return ErrProductBlocked
    }

    p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductDeleted{
        ID:     p.id,
        UserID: userID,
        Reason: reason,
    }))

    return nil
}

// Restore восстанавливает удалённый товар.
func (p *Product) Restore(userID string) error {
    if p.status != ProductStatusDeleted {
        return ErrProductNotDeleted
    }

    p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductRestored{
        ID:     p.id,
        UserID: userID,
    }))

    return nil
}

// UpdatePrice обновляет цену товара.
func (p *Product) UpdatePrice(userID string, price uint64) error {
    if price > maxProductPrice {
        return ErrProductPriceExceeded
    }

    p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductPriceChanged{
        ID:             p.id,
        UserID:         userID,
        Price:          price,
        ResetToPending: p.price != 0 && p.priceChangeExceedsThreshold(p.price, price),
    }))

    return nil
}

// priceChangeExceedsThreshold возвращает true, если изменение цены превышает 30%.
func (p *Product) priceChangeExceedsThreshold(oldPrice, newPrice uint64) bool {
    if oldPrice == 0 {
        return false
    }

    diff := newPrice
    if newPrice > oldPrice {
        diff = newPrice - oldPrice
    } else {
        diff = oldPrice - newPrice
    }

    return diff*100 > oldPrice*30
}

// UpdateQuantity обновляет количество товара на складе.
func (p *Product) UpdateQuantity(userID string, quantity uint64) error {
    p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductQuantityChanged{
        ID:       p.id,
        UserID:   userID,
        Quantity: quantity,
    }))

    return nil
}

// Block блокирует товар.
func (p *Product) Block(moderatorID, reason string) error {
    if p.status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }

    p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductBlocked{
        ID:          p.id,
        ModeratorID: moderatorID,
        Reason:      reason,
    }))

    return nil
}

// Unblock разблокирует товар.
func (p *Product) Unblock(moderatorID string) error {
    p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductUnblocked{
        ID:          p.id,
        ModeratorID: moderatorID,
    }))

    return nil
}

func (p *Product) EventList() []eventsdomain.Event {
    return p.events
}

func (p *Product) AddAndApplyEvent(event eventsdomain.Event) {
    switch e := event.Payload().(type) {
    case ProductCreated:
        p.id = e.ID
        p.userID = e.UserID
        p.name = e.Name
        p.category = e.Category
        p.price = e.Price
        p.quantity = e.Quantity
        p.description = e.Description
        p.status = ProductStatusPending
    case ProductLoaded:
        p.id = e.ID
        p.userID = e.UserID
        p.name = e.Name
        p.category = e.Category
        p.price = e.Price
        p.quantity = e.Quantity
        p.description = e.Description
        p.createdAt = e.CreatedAt
        p.updatedAt = e.UpdatedAt
        p.previouslyRejected = e.PreviouslyRejected
        p.autoRejected = e.RejectionReason == ProductRejectionReasonAuto
        p.status = e.Status
        p.approveReason = e.ApproveReason
        p.rejectionReason = e.RejectionReason
    case ProductUpdated:
        p.userID = e.UserID
        p.name = e.Name
        p.category = e.Category
        p.price = e.Price
        p.quantity = e.Quantity
        p.description = e.Description
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
    case ProductApproved:
        p.status = ProductStatusApproved
        p.approveReason = e.Reason
    case ProductAutoApproved:
        p.status = ProductStatusApproved
        p.approveReason = e.Reason
    case ProductRejected:
        p.status = ProductStatusRejected
        p.rejectionReason = e.Reason
        p.previouslyRejected = true
        p.autoRejected = e.Reason == ProductRejectionReasonAuto
    case ProductDeleted:
        p.status = ProductStatusDeleted
        p.approveReason = ""
        p.rejectionReason = ""
    case ProductRestored:
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
    case ProductPriceChanged:
        p.price = e.Price
        if e.ResetToPending {
            p.status = ProductStatusPending
            p.approveReason = ""
            p.rejectionReason = ""
        }
    case ProductQuantityChanged:
        p.quantity = e.Quantity
    case ProductBlocked:
        p.status = ProductStatusBlocked
    case ProductUnblocked:
        p.status = ProductStatusPending
    }

    p.version = event.Version()
    p.events = append(p.events, event)
}

func (p *Product) CleanEventList() {
    p.events = nil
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

func (p *Product) Price() uint64 {
    return p.price
}

func (p *Product) Quantity() uint64 {
    return p.quantity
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
