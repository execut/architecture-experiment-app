package domain

// EventTypeProductCreated — тип события создания товара.
const EventTypeProductCreated = "product_created"

// EventTypeProductUpdated — тип события обновления товара.
const EventTypeProductUpdated = "product_updated"

// EventTypeProductApproved — тип события одобрения товара.
const EventTypeProductApproved = "product_approved"

// EventTypeProductRejected — тип события отклонения товара.
const EventTypeProductRejected = "product_rejected"

// EventTypeProductAutoApproved — тип события автоматического одобрения товара.
const EventTypeProductAutoApproved = "product_auto_approved"

// EventTypeProductDeleted — тип события удаления товара.
const EventTypeProductDeleted = "product_deleted"

// EventTypeProductRestored — тип события восстановления товара.
const EventTypeProductRestored = "product_restored"

// EventTypeProductPriceChanged — тип события изменения цены товара.
const EventTypeProductPriceChanged = "product_price_changed"

// EventTypeProductQuantityChanged — тип события изменения количества товара.
const EventTypeProductQuantityChanged = "product_quantity_changed"

// EventTypeProductBlocked — тип события блокировки товара.
const EventTypeProductBlocked = "product_blocked"

// EventTypeProductUnblocked — тип события разблокировки товара.
const EventTypeProductUnblocked = "product_unblocked"

// EventProductCreated — бизнес-событие создания товара.
type EventProductCreated struct {
	Name        Name
	UserID      UserID
	Status      Status
	Category    Category
	Price       Price
	Quantity    Quantity
	Description Description
}

// EventProductUpdated — бизнес-событие обновления товара.
type EventProductUpdated struct {
	Name        Name
	Category    *Category
	Price       *Price
	Quantity    *Quantity
	Description *Description
}

// EventProductApproved — бизнес-событие одобрения товара.
type EventProductApproved struct {
	ModeratorID UserID
	Name        Name
	Reason      ApproveReason
}

// EventProductRejected — бизнес-событие отклонения товара.
type EventProductRejected struct {
	ModeratorID UserID
	Name        Name
	Reason      RejectionReason
}

// EventProductAutoApproved — бизнес-событие автоматического одобрения товара.
type EventProductAutoApproved struct {
	Name   Name
	Reason ApproveReason
}

// EventProductDeleted — бизнес-событие удаления товара.
type EventProductDeleted struct {
	Name   Name
	Reason string
}

// EventProductRestored — бизнес-событие восстановления товара.
type EventProductRestored struct {
	Name Name
}

// EventProductPriceChanged — бизнес-событие изменения цены товара.
type EventProductPriceChanged struct {
	Name  Name
	Price Price
}

// EventProductQuantityChanged — бизнес-событие изменения количества товара.
type EventProductQuantityChanged struct {
	Name     Name
	Quantity Quantity
}

// EventProductBlocked — бизнес-событие блокировки товара.
type EventProductBlocked struct {
	Name        Name
	ModeratorID UserID
	Reason      string
}

// EventProductUnblocked — бизнес-событие разблокировки товара.
type EventProductUnblocked struct {
	Name        Name
	ModeratorID UserID
}
