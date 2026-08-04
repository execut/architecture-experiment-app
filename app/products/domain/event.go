package domain

// ProductCreated — событие создания товара.
type ProductCreated struct {
    ProductID          ProductID
    UserID             UserID
    Name               ProductName
    Category           ProductCategory
    Price              Price
    Quantity           Quantity
    LowStockThreshold  LowStockThreshold
    Description        Description
}

// ProductUpdated — событие обновления названия товара.
type ProductUpdated struct {
    Name ProductName
}

// ProductApproved — событие одобрения товара.
type ProductApproved struct {
    Name          ProductName
    ModeratorID   ModeratorID
    ApproveReason ApproveReason
}

// ProductRejected — событие отклонения товара.
type ProductRejected struct {
    Name            ProductName
    ModeratorID     ModeratorID
    RejectionReason RejectionReason
}

// ProductAutoApproved — событие автоматического одобрения товара.
type ProductAutoApproved struct {
    Name          ProductName
    ApproveReason ApproveReason
}

// ProductDeleted — событие удаления товара.
type ProductDeleted struct {
}

// ProductRestored — событие восстановления товара.
type ProductRestored struct {
}

// ProductPriceChanged — событие изменения цены товара.
type ProductPriceChanged struct {
    Price Price
}

// ProductQuantityChanged — событие изменения количества товара.
type ProductQuantityChanged struct {
    Quantity Quantity
}

// ProductBlocked — событие блокировки товара.
type ProductBlocked struct {
    ModeratorID ModeratorID
}

// ProductUnblocked — событие разблокировки товара.
type ProductUnblocked struct {
}
