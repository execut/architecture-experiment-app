package domain

type ProductEvent string

const (
    ProductEventCreated      ProductEvent = "product_created"
    ProductEventUpdated      ProductEvent = "product_updated"
    ProductEventApproved     ProductEvent = "product_approved"
    ProductEventRejected     ProductEvent = "product_rejected"
    ProductEventAutoApproved ProductEvent = "product_auto_approved"
    ProductEventDeleted      ProductEvent = "product_deleted"
    ProductEventRestored     ProductEvent = "product_restored"
    ProductEventPriceChanged ProductEvent = "product_price_changed"
    ProductEventQuantityChanged ProductEvent = "product_quantity_changed"
    ProductEventBlocked     ProductEvent = "product_blocked"
    ProductEventUnblocked   ProductEvent = "product_unblocked"
)

type ProductCreated struct {
    ID             ProductID
    UserID         UserID
    Name           ProductName
    Category       ProductCategory
    Price          ProductPrice
    Quantity       ProductQuantity
    Description    ProductDescription
    IdempotencyKey string
}

type ProductUpdated struct {
    ID          ProductID
    Name        ProductName
    Category    ProductCategory
    Price       ProductPrice
    Quantity    ProductQuantity
    Description ProductDescription
}

type ProductApproved struct {
    ID            ProductID
    ModeratorID   string
    Name          ProductName
    ApproveReason ProductApproveReason
}

type ProductRejected struct {
    ID              ProductID
    ModeratorID     string
    Name            ProductName
    RejectionReason ProductRejectionReason
}

type ProductAutoApproved struct {
    ID            ProductID
    Name          ProductName
    ApproveReason ProductApproveReason
}

type ProductDeleted struct {
    ID     ProductID
    Reason string
}

type ProductRestored struct {
    ID ProductID
}

type ProductPriceChanged struct {
    ID              ProductID
    Price           ProductPrice
    ResetModeration bool
}

type ProductQuantityChanged struct {
    ID       ProductID
    Quantity ProductQuantity
}

type ProductBlocked struct {
    ID     ProductID
    Reason string
}

type ProductUnblocked struct {
    ID ProductID
}
