package domain

type ProductEvent string

const (
	EventProductCreated ProductEvent = "product_created"
)

type ProductCreated struct {
	ProductID string
	Name      string
}
