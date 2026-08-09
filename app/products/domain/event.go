package domain

// ProductCreated — бизнес-событие о создании товара.
type ProductCreated struct {
    UserID UserID
    Name   string
}
