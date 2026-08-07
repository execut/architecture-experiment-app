package domain

const (
	EventProductCreated = "product_created"
	EventProductUpdated = "product_updated"
)

type ProductCreated struct {
	Name   string
	UserID string
}

type ProductNameUpdated struct {
	Name string
}
