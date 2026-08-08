package domain

type ProductEventType string

const (
    EventProductCreated      ProductEventType = "product_created"
    EventProductAutoApproved ProductEventType = "product_auto_approved"
)

type ProductEvent struct {
    Event         ProductEventType
    Name          string
    ApproveReason ProductApproveReason
}
