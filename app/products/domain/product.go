package domain

import (
    "errors"
    "strings"
    "unicode/utf8"
)

var (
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
    ErrProductCannotBeApproved    = errors.New("product cannot be approved")
)

const maxProductPrice = 10_000_000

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

// Product — агрегат товара. Корень агрегата для всех операций с товаром.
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
    idempotencyKey  string
    createdAt       string
    updatedAt       string
    version         int
}

func NewProduct(id ProductID, userID UserID, name string, category string, description string, price uint64, quantity uint64, requirePriceQuantity bool, idempotencyKey string) (*Product, error) {
    name = normalizeName(name)
    if name == "" {
        return nil, ErrProductNameRequired
    }
    if utf8.RuneCountInString(name) > 200 {
        return nil, ErrProductNameTooLong
    }
    if price > maxProductPrice {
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

    return &Product{
        id:             id,
        userID:         userID,
        name:           name,
        category:       category,
        description:    description,
        price:          price,
        quantity:       quantity,
        status:         ProductStatusPending,
        idempotencyKey: idempotencyKey,
        version:        0,
    }, nil
}

// normalizeName убирает лишние пробелы в названии: обрезает по краям и схлопывает внутренние.
func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

// LoadProduct восстанавливает Product из сохранённых данных без валидации.
// Используется репозиторием для реконструкции доменного объекта из строки БД.
func LoadProduct(id ProductID, userID UserID, name string, category string, description string, price uint64, quantity uint64, status ProductStatus, approveReason ProductApproveReason, rejectionReason ProductRejectionReason, version int) *Product {
    return &Product{
        id:              id,
        userID:          userID,
        name:            name,
        category:        category,
        description:     description,
        price:           price,
        quantity:        quantity,
        status:          status,
        approveReason:   approveReason,
        rejectionReason: rejectionReason,
        version:         version,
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

func (p *Product) Price() uint64 {
    return p.price
}

func (p *Product) Quantity() uint64 {
    return p.quantity
}

func (p *Product) IdempotencyKey() string {
    return p.idempotencyKey
}

func (p *Product) SetTimestamps(createdAt string, updatedAt string) {
    p.createdAt = createdAt
    p.updatedAt = updatedAt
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

func (p *Product) Version() int {
    return p.version
}

func (p *Product) Approve(moderatorID string, reason string) error {
    if p.userID.String() == moderatorID {
        return ErrSelfModeration
    }

    if p.status == ProductStatusRejected && p.rejectionReason == ProductRejectionReasonAuto {
        return ErrProductCannotBeApproved
    }

    if p.status == ProductStatusApproved {
        return ErrProductAlreadyApproved
    }

    approveReason := reason
    if approveReason == "" {
        approveReason = string(ProductApproveReasonModerator)
    }

    p.status = ProductStatusApproved
    p.approveReason = ProductApproveReason(approveReason)
    p.rejectionReason = ""

    return nil
}

func (p *Product) Reject(moderatorID string, reason string, repeat bool) error {
    if p.status == ProductStatusRejected {
        return ErrProductAlreadyRejected
    }

    rejectionReason := reason
    if rejectionReason == "" {
        rejectionReason = string(ProductRejectionReasonModerator)
    } else if repeat {
        if utf8.RuneCountInString(rejectionReason) < 50 {
            return ErrSecondRejectReasonTooShort
        }
    } else if utf8.RuneCountInString(rejectionReason) < 10 {
        return ErrRejectReasonTooShort
    }

    p.status = ProductStatusRejected
    p.rejectionReason = ProductRejectionReason(rejectionReason)
    p.approveReason = ""

    return nil
}

func (p *Product) ChangePrice(price uint64) error {
    if price > maxProductPrice {
        return ErrProductPriceExceeded
    }

    if p.price > 0 {
        oldPrice := p.price
        var diff uint64
        if price > oldPrice {
            diff = price - oldPrice
        } else {
            diff = oldPrice - price
        }
        if diff > oldPrice*30/100 {
            p.status = ProductStatusPending
            p.approveReason = ""
            p.rejectionReason = ""
        }
    }

    p.price = price

    return nil
}

func (p *Product) ChangeQuantity(quantity uint64) {
    p.quantity = quantity
}

func (p *Product) ChangeCategory(category string) {
    p.category = category
}

func (p *Product) ChangeDescription(description string) {
    p.description = description
}

func (p *Product) Block(moderatorID string) error {
    if p.status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }

    p.status = ProductStatusBlocked

    return nil
}

func (p *Product) Unblock(moderatorID string) {
    p.status = ProductStatusPending
}

func (p *Product) Delete(userID string) error {
    if p.status == ProductStatusBlocked {
        return ErrProductBlocked
    }

    if p.status == ProductStatusDeleted {
        return ErrProductAlreadyDeleted
    }

    p.status = ProductStatusDeleted

    return nil
}

func (p *Product) Restore() {
    p.status = ProductStatusPending
    p.approveReason = ""
    p.rejectionReason = ""
}

func (p *Product) AutoApprove() {
    p.status = ProductStatusApproved
    p.approveReason = ProductApproveReasonAuto
    p.rejectionReason = ""
}

// AutoRejectIfFraudulent автоматически отклоняет товар, если в описании есть мошеннические ключевые слова.
func (p *Product) AutoRejectIfFraudulent() bool {
    lower := strings.ToLower(p.description)
    if strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%") {
        p.status = ProductStatusRejected
        p.rejectionReason = ProductRejectionReasonAuto
        p.approveReason = ""

        return true
    }

    return false
}

// AutoApproveIfEligible автоматически одобряет товар, если его название Кот или Собака
// и цена не превышает 5000.
func (p *Product) AutoApproveIfEligible() bool {
    if p.name != "Кот" && p.name != "Собака" {
        return false
    }

    if p.price > 5000 {
        return false
    }

    p.AutoApprove()

    return true
}

func (p *Product) Rename(name string) error {
    name = normalizeName(name)
    if p.name == name {
        return ErrProductNameNotChanged
    }

    if name == "" {
        return ErrProductNameRequired
    }

    p.name = name
    p.status = ProductStatusPending
    p.approveReason = ""
    p.rejectionReason = ""

    return nil
}
