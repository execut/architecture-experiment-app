package domain

import "github.com/google/uuid"

const (
	EventProductCreated         = "product_created"
	EventProductUpdated         = "product_updated"
	EventProductApproved        = "product_approved"
	EventProductRejected        = "product_rejected"
	EventProductAutoApproved    = "product_auto_approved"
	EventProductQuantityChanged = "product_quantity_changed"
	EventProductPriceChanged    = "product_price_changed"
	EventProductBlocked         = "product_blocked"
	EventProductDeleted         = "product_deleted"

	ApproveReasonAuto      = "Auto"
	ApproveReasonModerator = "Moderator"

	RejectionReasonAuto      = "Auto"
	RejectionReasonModerator = "Moderator"
)

// Event — бизнес-событие товара.
type Event struct {
	id              string
	eventType       string
	moderatorID     string
	name            string
	approveReason   string
	rejectionReason string
	reason          string
	price           uint64
	quantity        uint64
}

func NewEvent(eventType, moderatorID, name, approveReason, rejectionReason string) *Event {
	return &Event{
		id:              uuid.NewString(),
		eventType:       eventType,
		moderatorID:     moderatorID,
		name:            name,
		approveReason:   approveReason,
		rejectionReason: rejectionReason,
	}
}

func RestoreEvent(id, eventType, moderatorID, name, approveReason, rejectionReason, reason string, price, quantity uint64) *Event {
	return &Event{
		id:              id,
		eventType:       eventType,
		moderatorID:     moderatorID,
		name:            name,
		approveReason:   approveReason,
		rejectionReason: rejectionReason,
		reason:          reason,
		price:           price,
		quantity:        quantity,
	}
}

func (e *Event) ID() string {
	return e.id
}

func (e *Event) EventType() string {
	return e.eventType
}

func (e *Event) ModeratorID() string {
	return e.moderatorID
}

func (e *Event) Name() string {
	return e.name
}

func (e *Event) ApproveReason() string {
	return e.approveReason
}

func (e *Event) RejectionReason() string {
	return e.rejectionReason
}

func (e *Event) Quantity() uint64 {
	return e.quantity
}

func (e *Event) Price() uint64 {
	return e.price
}

func (e *Event) Reason() string {
	return e.reason
}

// WithQuantity задаёт количество для события.
func (e *Event) WithQuantity(quantity uint64) *Event {
	e.quantity = quantity

	return e
}

// WithPrice задаёт цену для события.
func (e *Event) WithPrice(price uint64) *Event {
	e.price = price

	return e
}

// WithReason задаёт причину для события.
func (e *Event) WithReason(reason string) *Event {
	e.reason = reason

	return e
}
