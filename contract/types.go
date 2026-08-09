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
	ProductRejectionReasonAuto      ProductRejectionReason = "Auto" // task 62: автоматическое отклонение по ключевым словам в описании
)

const (
	ProductStatusPending  ProductStatus = "pending"
	ProductStatusApproved ProductStatus = "approved"
	ProductStatusRejected ProductStatus = "rejected"
	ProductStatusDeleted  ProductStatus = "deleted"
	ProductStatusBlocked  ProductStatus = "blocked"
)

type CreateProduct struct {
	ProductID            string
	UserID               string
	Name                 string
	Category             string
	Price                uint64
	Quantity             uint64
	LowStockThreshold    uint64
	RequirePriceQuantity bool   // task 39: при true Price > 0 и Quantity > 0 обязательны
	Description          string // task 41
	IdempotencyKey       string // task 58
}

type UpdateProduct struct {
	ProductID string
	UserID    string
	Name      string
	// task 42: опциональные поля для расширенного обновления (nil = не обновлять)
	NewCategory    *string
	NewPrice       *uint64
	NewQuantity    *uint64
	NewDescription *string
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
	Reason    string // task 54
}

type RestoreProduct struct {
	ProductID string
	UserID    string
}

type BlockProduct struct {
	ProductID   string
	ModeratorID string
	Reason      string // task 52
}

type UnblockProduct struct {
	ProductID   string
	ModeratorID string
}

type GetProduct struct {
	ProductID         string
	IncludeTimestamps bool // task 46: при true заполняет CreatedAt/UpdatedAt
}

type PendingProducts struct {
	Page  uint64 // task 47
	Limit uint64 // 0 = без лимита
}

type RejectedProducts struct {
	Page  uint64 // task 47
	Limit uint64
}

type ListProducts struct {
	Status      ProductStatus
	Category    string
	PriceFrom   uint64
	PriceTo     uint64
	SortBy      string
	SortOrder   string
	CreatedFrom string // task 48
	CreatedTo   string // task 48
}

type SearchProducts struct {
	Query    string
	SearchIn string // task 49: "name" | "description" | "all"
}

type ProductHistory struct {
	ProductID string
	EventType ProductEvent // task 51: фильтр по типу события
	DateFrom  string       // task 57
	DateTo    string       // task 57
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
	Description       string // task 41
	CreatedAt         string // task 46
	UpdatedAt         string // task 46
	IdempotencyKey    string // task 58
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
	Reason            string // task 54: причина удаления
}

type ModerationStatistics struct {
	DateFrom string
	DateTo   string
}

type ModerationStats struct {
	PeriodStart   string
	PeriodEnd     string
	TotalCreated  uint64
	TotalApproved uint64
	TotalRejected uint64
	ByModerator   []ModeratorStat // task 56
}

type ModeratorStat struct {
	ModeratorID    string
	TotalApproved  uint64
	TotalRejected  uint64
	AvgTimeSeconds float64
}
