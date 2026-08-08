package domain

type ProductEvent string

const (
	EventProductCreated ProductEvent = "product_created"
	EventProductUpdated ProductEvent = "product_updated"
	EventProductApproved ProductEvent = "product_approved"
)

type ProductCreated struct {
	ProductID string
	Name      string
}

type ProductUpdated struct {
	Name string
}

type ProductApproved struct {
	ModeratorID string
}
