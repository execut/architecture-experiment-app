package domain

import "github.com/google/uuid"

const (
	EventProductCreated      = "product_created"
	EventProductAutoApproved = "product_auto_approved"

	ApproveReasonAuto      = "Auto"
	ApproveReasonModerator = "Moderator"
)

// Event — бизнес-событие товара.
type Event struct {
	id            string
	eventType     string
	moderatorID   string
	name          string
	approveReason string
}

func NewEvent(eventType, moderatorID, name, approveReason string) *Event {
	return &Event{
		id:            uuid.NewString(),
		eventType:     eventType,
		moderatorID:   moderatorID,
		name:          name,
		approveReason: approveReason,
	}
}

func RestoreEvent(id, eventType, moderatorID, name, approveReason string) *Event {
	return &Event{
		id:            id,
		eventType:     eventType,
		moderatorID:   moderatorID,
		name:          name,
		approveReason: approveReason,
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
