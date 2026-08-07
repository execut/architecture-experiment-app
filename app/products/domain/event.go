package domain

type ProductCreated struct {
    Name   string
    UserID string
}

type ProductUpdated struct {
    Name string
}

type ProductApproved struct {
    ApproveReason string
    ModeratorID   string
}

type ProductRejected struct {
    RejectionReason string
    ModeratorID     string
}

type ProductAutoApproved struct {
    Name          string
    ApproveReason string
}
