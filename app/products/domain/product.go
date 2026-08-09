package domain

import (
    "errors"

    pevent "architecture-bricks/pkg/optimistic-locking/business-events/domain"
)

var ErrProductNameRequired = errors.New("product name is required")

var _ pevent.Entity = (*Product)(nil)

// ProductStatus — статус товара.
type ProductStatus string

const (
    ProductStatusPending ProductStatus = "pending"
)

// Product — агрегат товара.
type Product struct {
    id      ProductID
    userID  UserID
    name    string
    status  ProductStatus
    version int64
    events  []pevent.Event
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

func (p *Product) Status() ProductStatus {
    return p.status
}

func (p *Product) Version() int64 {
    return p.version
}

// Create — создание товара с указанным идентификатором пользователя и названием.
func (p *Product) Create(userID UserID, name string) error {
    if name == "" {
        return ErrProductNameRequired
    }

    p.AddAndApplyEvent(pevent.NewEvent(p.version+1, ProductCreated{
        UserID: userID,
        Name:   name,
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
        p.status = ProductStatusPending
        p.version = event.Version()
    }
}

func (p *Product) CleanEventList() {
    p.events = nil
}
