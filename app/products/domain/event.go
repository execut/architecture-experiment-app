package domain

// ProductCreated — бизнес-событие, возникающее при создании товара.
type ProductCreated struct {
	UserID string
	Name   string
}

// ProductUpdated — бизнес-событие, возникающее при обновлении товара.
type ProductUpdated struct {
	Name string
}
