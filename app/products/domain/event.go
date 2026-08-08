package domain

const (
	EventProductCreated = "product_created"
	EventProductUpdated = "product_updated"
	EventProductApproved = "product_approved"
	EventProductRejected = "product_rejected"
	EventProductAutoApproved = "product_auto_approved"
	EventProductDeleted = "product_deleted"
	EventProductRestored = "product_restored"
	EventProductPriceChanged = "product_price_changed"
	EventProductQuantityChanged = "product_quantity_changed"
	EventProductBlocked = "product_blocked"
	EventProductUnblocked = "product_unblocked"
	EventProductCategoryChanged = "product_category_changed"
	EventProductDescriptionChanged = "product_description_changed"
	EventProductAutoRejected = "product_auto_rejected"
)

type ProductCreated struct {
	Name              string
	UserID            string
	Category          string
	Price             uint64
	Quantity          uint64
	LowStockThreshold uint64
	Description       string
	IdempotencyKey    string
}

type ProductNameUpdated struct {
	Name string
}

type ProductApproveReason string

const (
	ApproveReasonModerator ProductApproveReason = "Moderator"
	ApproveReasonAuto      ProductApproveReason = "Auto"
)

type ProductApproved struct {
	ModeratorID   string
	ApproveReason ProductApproveReason
}

type ProductAutoApproved struct {
	ApproveReason ProductApproveReason
}

type ProductRejectionReason string

const (
	RejectionReasonModerator ProductRejectionReason = "Moderator"
	RejectionReasonAuto      ProductRejectionReason = "Auto"
)

type ProductRejected struct {
	ModeratorID     string
	RejectionReason ProductRejectionReason
}

type ProductAutoRejected struct {
	RejectionReason ProductRejectionReason
}

type ProductDeleted struct {
	Reason string
}

type ProductRestored struct{}

type ProductPriceUpdated struct {
	Price uint64
}

type ProductQuantityUpdated struct {
	Quantity uint64
}

type ProductBlocked struct {
	Reason string
}

type ProductUnblocked struct{}

type ProductCategoryUpdated struct {
	Category string
}

type ProductDescriptionUpdated struct {
	Description string
}
