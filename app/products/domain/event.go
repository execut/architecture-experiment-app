package domain

// EventTypeProductCreated — тип события создания товара.
const EventTypeProductCreated = "product_created"

// EventTypeProductUpdated — тип события обновления товара.
const EventTypeProductUpdated = "product_updated"

// EventProductCreated — бизнес-событие создания товара.
type EventProductCreated struct {
	Name   Name
	UserID UserID
	Status Status
}

// EventProductUpdated — бизнес-событие обновления товара.
type EventProductUpdated struct {
	Name Name
}
