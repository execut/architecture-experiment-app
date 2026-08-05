package domain

// EventName — имя бизнес-события.
type EventName string

const (
    EventProductCreated      EventName = "product_created"
    EventProductUpdated      EventName = "product_updated"
    EventProductApproved     EventName = "product_approved"
    EventProductAutoApproved EventName = "product_auto_approved"
    EventProductRejected     EventName = "product_rejected"
    EventProductDeleted      EventName = "product_deleted"
    EventProductRestored     EventName = "product_restored"
    EventProductPriceChanged EventName = "product_price_changed"
    EventProductQuantityChanged EventName = "product_quantity_changed"
    EventProductBlocked      EventName = "product_blocked"
    EventProductUnblocked    EventName = "product_unblocked"
)

// HistoryEntry — запись истории действий с товаром.
type HistoryEntry struct {
    ID              string
    Event           EventName
    ModeratorID     string
    Name            string
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
    Price           uint64
    Quantity        uint64
    Reason          string
}

// ProductCreated — событие о создании товара.
type ProductCreated struct {
    ID          string
    UserID      string
    Name        string
    Category    string
    Description string
    Price       uint64
    Quantity    uint64
    IdempotencyKey string
}

// ProductLoaded — событие о загрузке текущего состояния товара из хранилища.
type ProductLoaded struct {
    ID              string
    UserID          string
    Name            string
    Category        string
    Description     string
    Price           uint64
    Quantity        uint64
    CreatedAt       string
    UpdatedAt       string
    PreviouslyRejected bool
    Status          ProductStatus
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
}

// ProductUpdated — событие об обновлении товара.
type ProductUpdated struct {
    ID          string
    UserID      string
    Name        string
    Category    string
    Price       uint64
    Quantity    uint64
    Description string
}

// ProductApproved — событие об одобрении товара.
type ProductApproved struct {
    ID          string
    ModeratorID string
    Name        string
    Reason      ProductApproveReason
}

// ProductAutoApproved — событие об автоматическом одобрении товара.
type ProductAutoApproved struct {
    ID     string
    Name   string
    Reason ProductApproveReason
}

// ProductRejected — событие об отклонении товара.
type ProductRejected struct {
    ID          string
    ModeratorID string
    Name        string
    Reason      ProductRejectionReason
}

// ProductDeleted — событие об удалении товара.
type ProductDeleted struct {
    ID     string
    UserID string
    Reason string
}

// ProductRestored — событие о восстановлении товара.
type ProductRestored struct {
    ID     string
    UserID string
}

// ProductPriceChanged — событие об изменении цены товара.
type ProductPriceChanged struct {
    ID             string
    UserID         string
    Price          uint64
    ResetToPending bool
}

// ProductQuantityChanged — событие об изменении количества товара на складе.
type ProductQuantityChanged struct {
    ID       string
    UserID   string
    Quantity uint64
}

// ProductBlocked — событие о блокировке товара.
type ProductBlocked struct {
    ID          string
    ModeratorID string
    Reason      string
}

// ProductUnblocked — событие о разблокировке товара.
type ProductUnblocked struct {
    ID          string
    ModeratorID string
}
