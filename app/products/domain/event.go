package domain

const (
	EventProductCreated      = "product_created"
	EventProductUpdated      = "product_updated"
	EventProductApproved     = "product_approved"
	EventProductRejected     = "product_rejected"
	EventProductAutoApproved = "product_auto_approved"
	EventProductDeleted      = "product_deleted"
	EventProductRestored     = "product_restored"
	EventProductPriceChanged   = "product_price_changed"
	EventProductQuantityChanged = "product_quantity_changed"
	EventProductBlocked         = "product_blocked"
	EventProductUnblocked       = "product_unblocked"
)

// Event — бизнес-событие товара для истории.
type Event struct {
	ID              string
	Type            string
	ModeratorID     string
	Name            string
	ApproveReason   string
	RejectionReason string
	Price           uint64
	Quantity        uint64
	Category        string
	Reason          string
}
