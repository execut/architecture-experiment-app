package domain

// ProductCreated — бизнес-событие, возникающее при создании товара.
type ProductCreated struct {
	UserID string
	Name   string
}
