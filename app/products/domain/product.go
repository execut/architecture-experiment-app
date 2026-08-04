package domain

import (
    "errors"
    "strings"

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
)

var _ eventsdomain.Entity = (*Product)(nil)

type ProductStatus string

const (
    ProductStatusPending ProductStatus = "pending"
)

// Product — агрегат товара.
type Product struct {
    id      string
    userID  string
    name    string
    status  ProductStatus
    version int64
    events  []eventsdomain.Event
}

// NewProduct создаёт агрегат только по идентификатору. Создание самого товара
// выполняется через метод Create.
func NewProduct(id string) *Product {
    return &Product{id: id}
}

// Create создаёт товар с указанными пользователем и названием.
func (p *Product) Create(userID, name string) error {
    if _, err := uuid.Parse(p.id); err != nil {
        return ErrInvalidProductID
    }
    if _, err := uuid.Parse(userID); err != nil {
        return ErrInvalidUserID
    }
    name = strings.TrimSpace(name)
    if name == "" {
        return ErrProductNameRequired
    }

    p.AddAndApplyEvent(eventsdomain.NewEvent(1, ProductCreated{
        ID:     p.id,
        UserID: userID,
        Name:   name,
    }))

    return nil
}

// UpdateName обновляет название товара.
func (p *Product) UpdateName(userID, name string) error {
    name = strings.TrimSpace(name)
    if name == p.name {
        return ErrProductNameNotChanged
    }

    p.AddAndApplyEvent(eventsdomain.NewEvent(p.version+1, ProductUpdated{
        ID:     p.id,
        UserID: userID,
        Name:   name,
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
        p.status = ProductStatusPending
    case ProductLoaded:
        p.id = e.ID
        p.userID = e.UserID
        p.name = e.Name
        p.status = e.Status
    case ProductUpdated:
        p.userID = e.UserID
        p.name = e.Name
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

func (p *Product) Status() ProductStatus {
    return p.status
}

func (p *Product) Version() int64 {
    return p.version
}
