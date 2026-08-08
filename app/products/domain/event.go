package domain

type ProductCreated struct {
    Name     Name
    UserID   UserID
    Category Category
    Price    Price
    Quantity Quantity
}

type ProductUpdated struct {
    Name Name
}

type ProductApproved struct {
    Name        Name
    ModeratorID ModeratorID
    Reason      ApproveReason
}

type ProductAutoApproved struct {
    Name   Name
    Reason ApproveReason
}

type ProductRejected struct {
    Name        Name
    ModeratorID ModeratorID
    Reason      RejectionReason
}

type ProductDeleted struct{}

type ProductRestored struct{}
