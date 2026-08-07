package domain

const (
	EventProductCreated = "product_created"
)

type ProductCreated struct {
	Name   string
	UserID string
}
