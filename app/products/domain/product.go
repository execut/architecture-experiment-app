package domain

import (
    "errors"
    "strings"
    "time"
    "unicode/utf8"

    pevent "architecture-bricks/pkg/optimistic-locking/business-events/domain"
)

var ErrProductNameRequired = errors.New("product name is required")
var ErrProductNameNotChanged = errors.New("product name has not changed")
var ErrProductAlreadyApproved = errors.New("product already approved")
var ErrProductAlreadyRejected = errors.New("product already rejected")
var ErrProductAlreadyDeleted = errors.New("product already deleted")
var ErrProductPriceRequired = errors.New("product price is required")
var ErrProductQuantityRequired = errors.New("product quantity is required")
var ErrProductNameTooLong = errors.New("product name too long")
var ErrProductPriceExceeded = errors.New("product price exceeds maximum")
var ErrSelfModeration = errors.New("cannot moderate own product")
var ErrRejectReasonTooShort = errors.New("reject reason must be at least 10 characters")
var ErrSecondRejectReasonTooShort = errors.New("reject reason must be at least 50 characters for repeated rejection")
var ErrProductBlocked = errors.New("product blocked")
var ErrProductCannotBeApproved = errors.New("product cannot be approved")

var forbiddenKeywords = []string{"бесплатно", "гарантия 100%"}

const maxProductPrice uint64 = 10_000_000

var _ pevent.Entity = (*Product)(nil)

// ProductStatus — статус товара.
type ProductStatus string

const (
    ProductStatusPending  ProductStatus = "pending"
    ProductStatusApproved ProductStatus = "approved"
    ProductStatusRejected ProductStatus = "rejected"
    ProductStatusDeleted  ProductStatus = "deleted"
    ProductStatusBlocked  ProductStatus = "blocked"
)

// ProductApproveReason — причина одобрения товара.
type ProductApproveReason string

const (
    ProductApproveReasonModerator ProductApproveReason = "Moderator"
    ProductApproveReasonAuto      ProductApproveReason = "Auto"
)

const (
    autoApproveNameCat = "Кот"
    autoApproveNameDog = "Собака"
)

const maxAutoApprovePrice uint64 = 5000

// ProductRejectionReason — причина отклонения товара.
type ProductRejectionReason string

const (
    ProductRejectionReasonModerator ProductRejectionReason = "Moderator"
    ProductRejectionReasonAuto      ProductRejectionReason = "Auto"
)

// Product — агрегат товара.
type Product struct {
    id              ProductID
    userID          UserID
    name            string
    category        string
    description     string
    price           uint64
    quantity        uint64
    status          ProductStatus
    approveReason   ProductApproveReason
    rejectionReason ProductRejectionReason
    createdAt       time.Time
    updatedAt       time.Time
    idempotencyKey  string
    baseVersion     int64
    version         int64
    events          []pevent.Event
}

func NewProduct(id ProductID) *Product {
    return &Product{
        id:      id,
        status:  ProductStatusPending,
        version: 0,
    }
}

func (p *Product) ID() ProductID {
    return p.id
}

func (p *Product) UserID() UserID {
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

func (p *Product) CreatedAt() time.Time {
    return p.createdAt
}

func (p *Product) UpdatedAt() time.Time {
    return p.updatedAt
}

func (p *Product) SetIdempotencyKey(key string) {
    p.idempotencyKey = key
}

func (p *Product) IdempotencyKey() string {
    return p.idempotencyKey
}

func (p *Product) SetBaseVersion(v int64) {
    p.baseVersion = v
}

func (p *Product) BaseVersion() int64 {
    return p.baseVersion
}

func (p *Product) Price() uint64 {
    return p.price
}

func (p *Product) Quantity() uint64 {
    return p.quantity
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

// Create — создание товара с указанным идентификатором пользователя, названием, категорией, ценой, количеством и описанием.
func (p *Product) Create(userID UserID, name string, category string, price uint64, quantity uint64, requirePriceQuantity bool, description string) error {
    name = normalizeName(name)
    category = normalizeName(category)

    if name == "" {
        return ErrProductNameRequired
    }

    if err := validateName(name); err != nil {
        return err
    }

    if requirePriceQuantity {
        if price == 0 {
            return ErrProductPriceRequired
        }
        if quantity == 0 {
            return ErrProductQuantityRequired
        }
    }

    if price > maxProductPrice {
        return ErrProductPriceExceeded
    }

    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductCreated{
        UserID:      userID,
        Name:        name,
        Category:    category,
        Price:       price,
        Quantity:    quantity,
        Description: description,
    }))

    if (name == autoApproveNameCat || name == autoApproveNameDog) && price <= maxAutoApprovePrice {
        p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductAutoApproved{
            Name:          name,
            ApproveReason: ProductApproveReasonAuto,
        }))
    }

    if hasForbiddenKeyword(description) {
        p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductAutoRejected{
            RejectionReason: ProductRejectionReasonAuto,
        }))
    }

    return nil
}

// UpdateName — изменение названия товара.
func (p *Product) UpdateName(name string) error {
    name = normalizeName(name)

    if name == p.name {
        return ErrProductNameNotChanged
    }

    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductUpdated{
        Name: name,
    }))

    return nil
}

// UpdateDetails — обновление названия, категории, цены, количества и описания одним вызовом.
func (p *Product) UpdateDetails(name string, newCategory *string, newPrice *uint64, newDescription *string, newQuantity *uint64) error {
    name = normalizeName(name)

    nameChanged := name != p.name
    categoryChanged := newCategory != nil && *newCategory != p.category
    priceChanged := newPrice != nil && *newPrice != p.price
    descriptionChanged := newDescription != nil && *newDescription != p.description
    quantityChanged := newQuantity != nil && *newQuantity != p.quantity

    if !nameChanged && !categoryChanged && !priceChanged && !descriptionChanged && !quantityChanged {
        return ErrProductNameNotChanged
    }

    if newPrice != nil && *newPrice > maxProductPrice {
        return ErrProductPriceExceeded
    }

    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductUpdated{
        Name:        name,
        Category:    newCategory,
        Price:       newPrice,
        Quantity:    newQuantity,
        Description: newDescription,
    }))

    if hasForbiddenKeyword(p.description) {
        p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductAutoRejected{
            RejectionReason: ProductRejectionReasonAuto,
        }))
    }

    return nil
}

// hasForbiddenKeyword — проверяет, содержит ли описание запрещённые ключевые слова.
func hasForbiddenKeyword(description string) bool {
    lower := strings.ToLower(description)

    for _, kw := range forbiddenKeywords {
        if strings.Contains(lower, kw) {
            return true
        }
    }

    return false
}

// normalizeName — убирает лишние пробелы в названии товара.
func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

// validateName — проверяет корректность названия товара.
func validateName(name string) error {
    if utf8.RuneCountInString(name) > 200 {
        return ErrProductNameTooLong
    }

    return nil
}

// Delete — удаление товара.
func (p *Product) Delete(reason string) error {
    if p.status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }

    if p.status == ProductStatusBlocked {
        return ErrProductBlocked
    }

    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductDeleted{
        Reason: reason,
    }))

    return nil
}

// Restore — восстановление удалённого товара.
func (p *Product) Restore() error {
    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductRestored{}))

    return nil
}

// UpdatePrice — изменение цены товара.
func (p *Product) UpdatePrice(price uint64) error {
    if price > maxProductPrice {
        return ErrProductPriceExceeded
    }

    oldPrice := p.price
    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductPriceChanged{
        Price: price,
    }))

    if oldPrice > 0 {
        diff := int64(price) - int64(oldPrice)
        if diff < 0 {
            diff = -diff
        }
        if diff*100 > int64(oldPrice)*30 {
            p.status = ProductStatusPending
            p.approveReason = ""
            p.rejectionReason = ""
        }
    }

    return nil
}

// UpdateQuantity — изменение количества товара.
func (p *Product) UpdateQuantity(quantity uint64) error {
    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductQuantityChanged{
        Quantity: quantity,
    }))

    return nil
}

// Block — блокировка товара.
func (p *Product) Block(reason string) error {
    if p.status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }

    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductBlocked{
        Reason: reason,
    }))

    return nil
}

// Unblock — разблокировка товара.
func (p *Product) Unblock() error {
    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductUnblocked{}))

    return nil
}

// Approve — одобрение товара модератором с указанной причиной.
func (p *Product) Approve(moderatorID UserID, reason ProductApproveReason) error {
    if moderatorID == p.userID {
        return ErrSelfModeration
    }

    if p.status == ProductStatusRejected {
        return ErrProductCannotBeApproved
    }

    if p.status == ProductStatusApproved {
        return ErrProductAlreadyApproved
    }

    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductApproved{
        Name:          p.name,
        ModeratorID:   moderatorID,
        ApproveReason: reason,
    }))

    return nil
}

// Reject — отклонение товара модератором с указанной причиной.
func (p *Product) Reject(moderatorID UserID, reason ProductRejectionReason, isRepeated bool) error {
    if moderatorID == p.userID {
        return ErrSelfModeration
    }

    reasonStr := string(reason)
    if reasonStr == "" {
        reason = ProductRejectionReasonModerator
    } else if isRepeated {
        if utf8.RuneCountInString(reasonStr) < 50 {
            return ErrSecondRejectReasonTooShort
        }
    } else if utf8.RuneCountInString(reasonStr) < 10 {
        return ErrRejectReasonTooShort
    }

    if p.status == ProductStatusRejected {
        return ErrProductAlreadyRejected
    }

    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductRejected{
        Name:            p.name,
        ModeratorID:     moderatorID,
        RejectionReason: reason,
    }))

    return nil
}

func (p *Product) EventList() []pevent.Event {
    return p.events
}

func (p *Product) AddAndApplyEvent(event pevent.Event) {
    p.events = append(p.events, event)

    switch payload := event.Payload().(type) {
    case ProductCreated:
        p.userID = payload.UserID
        p.name = payload.Name
        p.category = payload.Category
        p.description = payload.Description
        p.price = payload.Price
        p.quantity = payload.Quantity
        p.status = ProductStatusPending
        p.createdAt = payload.CreatedAt
        p.updatedAt = payload.UpdatedAt
        p.version = event.Version()
    case ProductUpdated:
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
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
        p.version = event.Version()
    case ProductApproved:
        p.status = ProductStatusApproved
        p.approveReason = payload.ApproveReason
        p.version = event.Version()
    case ProductRejected:
        p.status = ProductStatusRejected
        p.rejectionReason = payload.RejectionReason
        p.version = event.Version()
    case ProductAutoApproved:
        p.status = ProductStatusApproved
        p.approveReason = payload.ApproveReason
        p.version = event.Version()
    case ProductDeleted:
        p.status = ProductStatusDeleted
        p.version = event.Version()
    case ProductRestored:
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
        p.version = event.Version()
    case ProductPriceChanged:
        p.price = payload.Price
        p.version = event.Version()
    case ProductQuantityChanged:
        p.quantity = payload.Quantity
        p.version = event.Version()
    case ProductBlocked:
        p.status = ProductStatusBlocked
        p.version = event.Version()
    case ProductUnblocked:
        p.status = ProductStatusPending
        p.approveReason = ""
        p.rejectionReason = ""
        p.version = event.Version()
    case ProductAutoRejected:
        p.status = ProductStatusRejected
        p.rejectionReason = payload.RejectionReason
        p.version = event.Version()
    }
}

func (p *Product) CleanEventList() {
    p.events = nil
}
