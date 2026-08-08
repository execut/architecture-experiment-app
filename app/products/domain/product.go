package domain

import (
	businessevents "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
	version "architecture-bricks/pkg/optimistic-locking/value-objects/domain"
)

var _ businessevents.Entity = (*Product)(nil)

// Product — агрегат товара.
type Product struct {
	id      ProductID
	userID  UserID
	name    Name
	status  Status
	version version.Version
	events  []businessevents.Event
}

func NewProduct(id ProductID) *Product {
	return &Product{
		id:      id,
		status:  StatusPending,
		version: version.NewInitialVersion(),
	}
}

// Create создаёт товар и порождает событие создания.
func (p *Product) Create(name Name, userID UserID) {
	p.AddAndApplyEvent(businessevents.NewEvent(p.version.Next(), EventProductCreated{
		Name:   name,
		UserID: userID,
		Status: StatusPending,
	}))
}

func (p *Product) ID() ProductID {
	return p.id
}

func (p *Product) Name() Name {
	return p.name
}

func (p *Product) UserID() UserID {
	return p.userID
}

func (p *Product) Status() Status {
	return p.status
}

func (p *Product) Version() version.Version {
	return p.version
}

func (p *Product) EventList() []businessevents.Event {
	return p.events
}

func (p *Product) CleanEventList() {
	p.events = nil
}

func (p *Product) AddAndApplyEvent(event businessevents.Event) {
	switch payload := event.Payload().(type) {
	case EventProductCreated:
		p.name = payload.Name
		p.userID = payload.UserID
		p.status = payload.Status
	}
	p.version = event.Version()
	p.events = append(p.events, event)
}
