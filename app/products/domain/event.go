package domain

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
