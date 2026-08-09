package domain

type ProductEventType string

const (
    EventProductCreated          ProductEventType = "product_created"
    EventProductUpdated          ProductEventType = "product_updated"
    EventProductApproved         ProductEventType = "product_approved"
    EventProductRejected         ProductEventType = "product_rejected"
    EventProductAutoApproved     ProductEventType = "product_auto_approved"
    EventProductQuantityChanged  ProductEventType = "product_quantity_changed"
    EventProductPriceChanged     ProductEventType = "product_price_changed"
    EventProductBlocked          ProductEventType = "product_blocked"
    EventProductDeleted          ProductEventType = "product_deleted"
)

type ProductEvent struct {
    ID              string
    Event           ProductEventType
    Name            string
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
    ModeratorID     string
    Quantity        uint64
    Price           uint64
    Reason          string
}
