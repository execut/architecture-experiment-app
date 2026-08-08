package domain

type ProductEvent string

const (
	EventProductCreated      ProductEvent = "product_created"
	EventProductUpdated      ProductEvent = "product_updated"
	EventProductApproved     ProductEvent = "product_approved"
	EventProductRejected     ProductEvent = "product_rejected"
	EventProductAutoApproved ProductEvent = "product_auto_approved"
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

type ProductAutoApproved struct {
	Name          string
	ApproveReason ProductApproveReason
}

type HistoryRow struct {
	EventType     ProductEvent
	Name          string
	ApproveReason ProductApproveReason
}
