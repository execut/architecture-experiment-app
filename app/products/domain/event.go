package domain

type ProductEvent string

const (
	EventProductCreated  ProductEvent = "product_created"
	EventProductUpdated  ProductEvent = "product_updated"
	EventProductApproved ProductEvent = "product_approved"
	EventProductRejected ProductEvent = "product_rejected"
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

type ProductRejected struct {
	ModeratorID string
}
