package domain

import (
    "encoding/json"
    "errors"

    events "architecture-bricks/pkg/optimistic-locking/business-events/domain"
)

const (
    EventTypeProductCreated  = "product_created"
    EventTypeProductUpdated  = "product_updated"
    EventTypeProductApproved = "product_approved"
)

// EventProductCreated — событие создания товара.
type EventProductCreated struct {
    UserID string
    Name   string
}

// EventProductUpdated — событие обновления названия товара.
type EventProductUpdated struct {
    Name string
}

// EventProductApproved — событие одобрения товара модератором.
type EventProductApproved struct {
    ModeratorID string
}

// EventFromStored восстанавливает доменное событие из сохранённого типа и payload.
func EventFromStored(eventType string, version int64, payload []byte) (events.Event, error) {
    switch eventType {
    case EventTypeProductCreated:
        var p EventProductCreated
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductUpdated:
        var p EventProductUpdated
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductApproved:
        var p EventProductApproved
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    default:
        return events.Event{}, errors.New("unknown event type")
    }
}
