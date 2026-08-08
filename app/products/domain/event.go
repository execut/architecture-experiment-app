package domain

type ProductCreated struct {
    Name   Name
    UserID UserID
}

type ProductUpdated struct {
    Name Name
}

type ProductApproved struct {
    Reason ApproveReason
}
