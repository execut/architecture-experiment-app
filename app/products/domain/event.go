package domain

type ProductEvent string

const (
	EventProductCreated      ProductEvent = "product_created"
	EventProductUpdated      ProductEvent = "product_updated"
	EventProductApproved     ProductEvent = "product_approved"
	EventProductRejected     ProductEvent = "product_rejected"
	EventProductAutoApproved ProductEvent = "product_auto_approved"
	EventProductDeleted      ProductEvent = "product_deleted"
	EventProductRestored     ProductEvent = "product_restored"
	EventProductPriceChanged ProductEvent = "product_price_changed"
	EventProductQuantityChanged ProductEvent = "product_quantity_changed"
	EventProductBlocked         ProductEvent = "product_blocked"
	EventProductUnblocked       ProductEvent = "product_unblocked"
)

type ProductCreated struct {
	ProductID         string
	Name              string
	Category          string
	Price             uint64
	Quantity          uint64
	LowStockThreshold uint64
	Description       string
}

type ProductUpdated struct {
	Name string
}

type ProductExtendedUpdated struct {
	Name        string
	Category    string
	Price       uint64
	Quantity    uint64
	Description string
}

type ProductApproved struct {
	ModeratorID   string
	Name          string
	ApproveReason ProductApproveReason
}

type ProductRejected struct {
	ModeratorID    string
	Name           string
	RejectionReason ProductRejectionReason
}

type ProductAutoApproved struct {
	Name          string
	ApproveReason ProductApproveReason
}

type ProductDeleted struct {
	Reason string
}

type ProductRestored struct {
}

type ProductPriceChanged struct {
	Price uint64
}

type ProductQuantityChanged struct {
	Quantity uint64
}

type ProductBlocked struct {
	ModeratorID string
	Reason      string
}

type ProductUnblocked struct {
	ModeratorID string
}

type HistoryRow struct {
	ID              string
	EventType       ProductEvent
	Name            string
	ModeratorID     string
	ApproveReason   ProductApproveReason
	RejectionReason ProductRejectionReason
	Quantity        uint64
	Price           uint64
	Reason          string
}
