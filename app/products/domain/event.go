package domain

type ProductEvent string

const (
	EventProductCreated ProductEvent = "product_created"
	EventProductUpdated ProductEvent = "product_updated"
)

type ProductCreated struct {
	ProductID string
	Name      string
}

type ProductUpdated struct {
	Name string
}
