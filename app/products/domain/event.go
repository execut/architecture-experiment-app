package domain

const (
	EventProductCreated = "product_created"
	EventProductUpdated = "product_updated"
	EventProductApproved = "product_approved"
)

type ProductCreated struct {
	Name   string
	UserID string
}

type ProductNameUpdated struct {
	Name string
}

type ProductApproveReason string

const (
	ApproveReasonModerator ProductApproveReason = "Moderator"
)

type ProductApproved struct {
	ModeratorID   string
	ApproveReason ProductApproveReason
}
