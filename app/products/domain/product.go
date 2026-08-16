package domain

import (
    pkgdomain "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
    pkgversion "architecture-bricks/pkg/optimistic-locking/value-objects/domain"
)

var _ pkgdomain.Entity = (*Product)(nil)

type Product struct {
    id      ProductID
    userID  UserID
    name    ProductName
    status  ProductStatus
    version pkgversion.Version
    events  []pkgdomain.Event
}

func NewProduct(id ProductID) *Product {
    return &Product{
        id:      id,
        status:  ProductStatusPending,
        version: pkgversion.NewInitialVersion(),
        events:  []pkgdomain.Event{},
    }
}

func (p *Product) Create(userID UserID, name ProductName) {
    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductCreated{
        ID:     p.id,
        UserID: userID,
        Name:   name,
    }))
}

func (p *Product) Rename(name ProductName) error {
    if p.name == name {
        return ErrProductNameNotChanged
    }

    p.AddAndApplyEvent(pkgdomain.NewEvent(p.version.Next(), ProductUpdated{
        ID:   p.id,
        Name: name,
    }))

    return nil
}

func (p *Product) AddAndApplyEvent(event pkgdomain.Event) {
    p.events = append(p.events, event)

    switch pl := event.Payload().(type) {
    case ProductCreated:
        p.userID = pl.UserID
        p.name = pl.Name
        p.version = event.Version()
    case ProductUpdated:
        p.name = pl.Name
        p.version = event.Version()
    }
}

func (p *Product) EventList() []pkgdomain.Event {
    return p.events
}

func (p *Product) CleanEventList() {
    p.events = nil
}

func (p *Product) ID() ProductID {
    return p.id
}

func (p *Product) UserID() UserID {
    return p.userID
}

func (p *Product) Name() ProductName {
    return p.name
}

func (p *Product) Version() pkgversion.Version {
    return p.version
}

func (p *Product) Status() ProductStatus {
    return p.status
}
