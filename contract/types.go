package contract

type ProductEvent string

type ProductApproveReason string

type ProductRejectionReason string

type ProductStatus string

const (
	EventProductCreated          ProductEvent = "product_created"
	EventProductUpdated          ProductEvent = "product_updated"
	EventProductApproved         ProductEvent = "product_approved"
	EventProductRejected         ProductEvent = "product_rejected"
	EventProductAutoApproved     ProductEvent = "product_auto_approved"
	EventProductDeleted          ProductEvent = "product_deleted"
	EventProductRestored         ProductEvent = "product_restored"
	EventProductBlocked          ProductEvent = "product_blocked"
	EventProductUnblocked        ProductEvent = "product_unblocked"
	EventProductPriceChanged     ProductEvent = "product_price_changed"
	EventProductQuantityChanged  ProductEvent = "product_quantity_changed"
)

const (
	ProductApproveReasonModerator ProductApproveReason = "Moderator"
	ProductApproveReasonAuto      ProductApproveReason = "Auto"
)

const (
	ProductRejectionReasonModerator ProductRejectionReason = "Moderator"
)

const (
	ProductStatusPending  ProductStatus = "pending"
	ProductStatusApproved ProductStatus = "approved"
	ProductStatusRejected ProductStatus = "rejected"
	ProductStatusDeleted  ProductStatus = "deleted"
	ProductStatusBlocked  ProductStatus = "blocked"
)

type CreateProduct struct {
	ProductID         string
	UserID            string
	Name              string
	Category          string
	Price             uint64
	Quantity          uint64
	LowStockThreshold uint64
}

type UpdateProduct struct {
	ProductID string
	UserID    string
	Name      string
}

type UpdateProductPrice struct {
	ProductID string
	UserID    string
	Price     uint64
}

type UpdateProductQuantity struct {
	ProductID string
	UserID    string
	Quantity  uint64
}

type ApproveProduct struct {
	ProductID   string
	ModeratorID string
	Reason      string
}

type RejectProduct struct {
	ProductID   string
	ModeratorID string
	Reason      string
}

type DeleteProduct struct {
	ProductID string
	UserID    string
}

type RestoreProduct struct {
	ProductID string
	UserID    string
}

type BlockProduct struct {
	ProductID   string
	ModeratorID string
}

type UnblockProduct struct {
	ProductID   string
	ModeratorID string
}

type GetProduct struct {
	ProductID string
}

type PendingProducts struct{}

type RejectedProducts struct{}

type ListProducts struct {
	Status    ProductStatus
	Category  string
	PriceFrom uint64
	PriceTo   uint64
	SortBy    string
	SortOrder string
}

type SearchProducts struct {
	Query string
}

type ProductHistory struct {
	ProductID string
}

type Product struct {
	ID                string
	Name              string
	UserID            string
	Status            ProductStatus
	ApproveReason     ProductApproveReason
	RejectionReason   ProductRejectionReason
	Category          string
	Price             uint64
	Quantity          uint64
	LowStockThreshold uint64
}

type ProductHistoryRow struct {
	ID                string
	Event             ProductEvent
	ModeratorID       string
	Name              string
	ApproveReason     ProductApproveReason
	RejectionReason   ProductRejectionReason
	Price             uint64
	Quantity          uint64
	Category          string
}

type ModerationStatistics struct {
	DateFrom string
	DateTo   string
}

type ModerationStats struct {
	PeriodStart  string
	PeriodEnd    string
	TotalCreated uint64
	TotalApproved uint64
	TotalRejected uint64
}
