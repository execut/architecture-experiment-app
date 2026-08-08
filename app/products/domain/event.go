package domain

// EventTypeProductCreated — тип события создания товара.
const EventTypeProductCreated = "product_created"

// EventTypeProductUpdated — тип события обновления товара.
const EventTypeProductUpdated = "product_updated"

// EventTypeProductApproved — тип события одобрения товара.
const EventTypeProductApproved = "product_approved"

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

// EventProductApproved — бизнес-событие одобрения товара.
type EventProductApproved struct {
	ModeratorID UserID
	Reason      ApproveReason
}
