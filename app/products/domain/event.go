package domain

import "time"

// ProductCreated — бизнес-событие о создании товара.
type ProductCreated struct {
    UserID      UserID
    Name        string
    Category    string
    Price       uint64
    Quantity    uint64
    Description string
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// ProductUpdated — бизнес-событие об изменении товара.
type ProductUpdated struct {
    Name        string
    Category    *string
    Price       *uint64
    Quantity    *uint64
    Description *string
}

// ProductApproved — бизнес-событие об одобрении товара.
type ProductApproved struct {
    Name          string
    ModeratorID   UserID
    ApproveReason ProductApproveReason
}

// ProductRejected — бизнес-событие об отклонении товара.
type ProductRejected struct {
    Name            string
    ModeratorID     UserID
    RejectionReason ProductRejectionReason
}

// ProductAutoApproved — бизнес-событие об автоматическом одобрении товара.
type ProductAutoApproved struct {
    Name          string
    ApproveReason ProductApproveReason
}

// ProductDeleted — бизнес-событие об удалении товара.
type ProductDeleted struct {
    Reason string
}

// ProductRestored — бизнес-событие о восстановлении товара.
type ProductRestored struct{}

// ProductPriceChanged — бизнес-событие об изменении цены товара.
type ProductPriceChanged struct {
    Price uint64
}

// ProductQuantityChanged — бизнес-событие об изменении количества товара.
type ProductQuantityChanged struct {
    Quantity uint64
}

// ProductBlocked — бизнес-событие о блокировке товара.
type ProductBlocked struct {
    Reason string
}

// ProductUnblocked — бизнес-событие о разблокировке товара.
type ProductUnblocked struct{}

// ProductAutoRejected — бизнес-событие об автоматическом отклонении товара.
type ProductAutoRejected struct {
    RejectionReason ProductRejectionReason
}
