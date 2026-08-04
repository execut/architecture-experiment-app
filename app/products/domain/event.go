package domain

type EventType string

const (
    EventProductCreated      EventType = "product_created"
    EventProductAutoApproved EventType = "product_auto_approved"
    EventProductApproved     EventType = "product_approved"
    EventProductRejected     EventType = "product_rejected"
    EventProductUpdated      EventType = "product_updated"
)

type Event struct {
    ID              string
    Type            EventType
    Name            string
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
    ModeratorID     string
}
