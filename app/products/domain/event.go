package domain

// ProductCreated — событие создания товара.
type ProductCreated struct {
    ProductID ProductID
    UserID    UserID
    Name      ProductName
}

// ProductUpdated — событие обновления названия товара.
type ProductUpdated struct {
    Name ProductName
}

// ProductApproved — событие одобрения товара.
type ProductApproved struct {
    ModeratorID   ModeratorID
    ApproveReason ApproveReason
}

// ProductRejected — событие отклонения товара.
type ProductRejected struct {
    ModeratorID     ModeratorID
    RejectionReason RejectionReason
}

// ProductAutoApproved — событие автоматического одобрения товара.
type ProductAutoApproved struct {
    Name          ProductName
    ApproveReason ApproveReason
}
