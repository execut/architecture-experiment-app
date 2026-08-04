package domain

// ProductCreated — событие создания товара.
type ProductCreated struct {
    ProductID ProductID
    UserID    UserID
    Name      ProductName
}
