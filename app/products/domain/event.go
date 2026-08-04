package domain

type EventType string

const (
    EventProductCreated        EventType = "product_created"
    EventProductAutoApproved   EventType = "product_auto_approved"
    EventProductApproved       EventType = "product_approved"
    EventProductRejected       EventType = "product_rejected"
    EventProductUpdated        EventType = "product_updated"
    EventProductQuantityChanged EventType = "product_quantity_changed"
    EventProductPriceChanged   EventType = "product_price_changed"
    EventProductBlocked        EventType = "product_blocked"
    EventProductDeleted        EventType = "product_deleted"
)

type Event struct {
    ID              string
    Type            EventType
    Name            string
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
    ModeratorID     string
    Price           uint64
    Quantity        uint64
    Category        string
    Reason          string
}
