package domain

// EventProductCreated — событие создания товара.
type EventProductCreated struct {
    UserID string
    Name   string
}

// EventProductUpdated — событие обновления названия товара.
type EventProductUpdated struct {
    Name string
}
