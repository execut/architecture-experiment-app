package domain

type ProductEvent string

const (
    ProductEventCreated      ProductEvent = "product_created"
    ProductEventAutoApproved ProductEvent = "product_auto_approved"
)

type ProductCreated struct {
    ID     ProductID
    UserID UserID
    Name   ProductName
}

type ProductUpdated struct {
    ID   ProductID
    Name ProductName
}

type ProductApproved struct {
    ID            ProductID
    ModeratorID   string
    ApproveReason ProductApproveReason
}

type ProductRejected struct {
    ID              ProductID
    ModeratorID     string
    RejectionReason ProductRejectionReason
}

type ProductAutoApproved struct {
    ID            ProductID
    Name          ProductName
    ApproveReason ProductApproveReason
}
