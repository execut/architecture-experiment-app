package domain

const (
	EventProductCreated = "product_created"
	EventProductUpdated = "product_updated"
	EventProductApproved = "product_approved"
	EventProductRejected = "product_rejected"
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

type ProductRejectionReason string

const (
	RejectionReasonModerator ProductRejectionReason = "Moderator"
)

type ProductRejected struct {
	ModeratorID     string
	RejectionReason ProductRejectionReason
}
