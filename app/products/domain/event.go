package domain

import (
    "encoding/json"
    "errors"

    events "architecture-bricks/pkg/optimistic-locking/business-events/domain"
)

const (
    EventTypeProductCreated      = "product_created"
    EventTypeProductUpdated      = "product_updated"
    EventTypeProductApproved     = "product_approved"
    EventTypeProductRejected     = "product_rejected"
    EventTypeProductAutoApproved = "product_auto_approved"
    EventTypeProductDeleted      = "product_deleted"
    EventTypeProductRestored     = "product_restored"
    EventTypeProductPriceChanged = "product_price_changed"
    EventTypeProductQuantityChanged = "product_quantity_changed"
    EventTypeProductBlocked      = "product_blocked"
    EventTypeProductUnblocked    = "product_unblocked"
    EventTypeProductCategoryChanged = "product_category_changed"
    EventTypeProductDescriptionChanged = "product_description_changed"
    EventTypeProductAutoRejected  = "product_auto_rejected"
)

// EventProductCreated — событие создания товара.
type EventProductCreated struct {
    UserID            string
    Name              string
    Category          string
    Description       string
    Price             uint64
    Quantity          uint64
    LowStockThreshold uint64
    IdempotencyKey    string
}

// EventProductUpdated — событие обновления названия товара.
type EventProductUpdated struct {
    Name string
}

// EventProductApproved — событие одобрения товара модератором.
type EventProductApproved struct {
    ModeratorID string
    Name        string
    Reason      string
}

// EventProductRejected — событие отклонения товара модератором.
type EventProductRejected struct {
    ModeratorID string
    Name        string
    Reason      string
}

// EventProductAutoApproved — событие автоматического одобрения товара.
type EventProductAutoApproved struct {
    Name string
}

// EventProductDeleted — событие удаления товара из каталога.
type EventProductDeleted struct {
    UserID string
    Reason string
}

// EventProductRestored — событие восстановления удалённого товара.
type EventProductRestored struct {
    UserID string
}

// EventProductPriceChanged — событие изменения цены товара.
type EventProductPriceChanged struct {
    Price              uint64
    RequiresModeration bool
}

// EventProductQuantityChanged — событие изменения количества товара.
type EventProductQuantityChanged struct {
    Quantity uint64
}

// EventProductBlocked — событие блокировки товара.
type EventProductBlocked struct {
    ModeratorID string
    Reason      string
}

// EventProductUnblocked — событие разблокировки товара.
type EventProductUnblocked struct {
    ModeratorID string
}

// EventProductCategoryChanged — событие изменения категории товара.
type EventProductCategoryChanged struct {
    Category string
}

// EventProductDescriptionChanged — событие изменения описания товара.
type EventProductDescriptionChanged struct {
    Description string
}

// EventProductAutoRejected — событие автоматического отклонения товара.
type EventProductAutoRejected struct {
    Description string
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
    case EventTypeProductRejected:
        var p EventProductRejected
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductAutoApproved:
        var p EventProductAutoApproved
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductDeleted:
        var p EventProductDeleted
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductRestored:
        var p EventProductRestored
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductPriceChanged:
        var p EventProductPriceChanged
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductQuantityChanged:
        var p EventProductQuantityChanged
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductBlocked:
        var p EventProductBlocked
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductUnblocked:
        var p EventProductUnblocked
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductCategoryChanged:
        var p EventProductCategoryChanged
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductDescriptionChanged:
        var p EventProductDescriptionChanged
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    case EventTypeProductAutoRejected:
        var p EventProductAutoRejected
        if err := json.Unmarshal(payload, &p); err != nil {
            return events.Event{}, err
        }

        return events.NewEvent(version, p), nil
    default:
        return events.Event{}, errors.New("unknown event type")
    }
}
