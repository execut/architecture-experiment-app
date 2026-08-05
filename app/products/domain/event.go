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

// ProductAutoRejected — событие автоматического отклонения товара.
type ProductAutoRejected struct {
	RejectionReason RejectionReason
}

// ProductDeleted — событие удаления товара.
type ProductDeleted struct {
	Reason string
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

// ProductCategoryChanged — событие изменения категории товара.
type ProductCategoryChanged struct {
    Category ProductCategory
}

// ProductDescriptionChanged — событие изменения описания товара.
type ProductDescriptionChanged struct {
    Description Description
}

// ProductBlocked — событие блокировки товара.
type ProductBlocked struct {
	ModeratorID ModeratorID
	Reason      string
}

// ProductUnblocked — событие разблокировки товара.
type ProductUnblocked struct {
}
