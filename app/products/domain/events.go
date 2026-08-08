package domain

type ProductEventType string

const (
    EventProductCreated      ProductEventType = "product_created"
    EventProductUpdated      ProductEventType = "product_updated"
    EventProductApproved     ProductEventType = "product_approved"
    EventProductRejected     ProductEventType = "product_rejected"
    EventProductAutoApproved ProductEventType = "product_auto_approved"
)

type ProductEvent struct {
    ID              string
    Event           ProductEventType
    Name            string
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
    ModeratorID     string
}
