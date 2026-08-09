package domain

// ProductCreated — бизнес-событие о создании товара.
type ProductCreated struct {
    UserID UserID
    Name   string
}

// ProductUpdated — бизнес-событие об изменении товара.
type ProductUpdated struct {
    Name string
}
