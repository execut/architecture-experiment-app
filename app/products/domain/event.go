package domain

type ProductCreatedPayload struct {
	Name        string
	User        string
	Category    string
	Price       uint64
	Quantity    uint64
	Description string
}

type ProductRenamedPayload struct {
	OldName string
	NewName string
	User    string
}

type ProductApprovedPayload struct {
	ModeratorID   string
	ApproveReason string
}

type ProductRejectedPayload struct {
	ModeratorID     string
	RejectionReason string
}

type ProductAutoApprovedPayload struct {
	ApproveReason string
}

type ProductDeletedPayload struct {
	User   string
	Reason string
}

type ProductRestoredPayload struct {
	User string
}

type ProductPriceChangedPayload struct {
	Price uint64
}

type ProductQuantityChangedPayload struct {
	Quantity uint64
}

type ProductCategoryChangedPayload struct {
	Category string
}

type ProductDescriptionChangedPayload struct {
	Description string
}

type ProductBlockedPayload struct {
	ModeratorID string
	Reason      string
}

type ProductUnblockedPayload struct {
	ModeratorID string
}
