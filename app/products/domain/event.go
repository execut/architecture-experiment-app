package domain

type ProductCreated struct {
    Name              string
    UserID            string
    Category          string
    Price             uint64
    Quantity          uint64
    LowStockThreshold uint64
    Description       string
    IdempotencyKey    string
}

type ProductUpdated struct {
    Name        string
    Category    *string
    Price       *uint64
    Quantity    *uint64
    Description *string
}

type ProductApproved struct {
    Name          string
    ApproveReason string
    ModeratorID   string
}

type ProductRejected struct {
    Name            string
    RejectionReason string
    ModeratorID     string
}

type ProductAutoApproved struct {
    Name          string
    ApproveReason string
}

type ProductDeleted struct {
    UserID string
    Reason string
}

type ProductRestored struct {
    UserID string
}

type ProductPriceChanged struct {
    Price uint64
}

type ProductQuantityChanged struct {
    Quantity uint64
}

type ProductBlocked struct {
    ModeratorID string
    Reason      string
}

type ProductUnblocked struct {
    ModeratorID string
}
