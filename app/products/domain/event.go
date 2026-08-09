package domain

// ProductCreated — бизнес-событие, возникающее при создании товара.
type ProductCreated struct {
	UserID         string
	Name           string
	Category       string
	Description    string
	Price          uint64
	Quantity       uint64
	IdempotencyKey string
}

// ProductUpdated — бизнес-событие, возникающее при обновлении товара.
type ProductUpdated struct {
	Name        string
	Category    string
	Description string
	Price       uint64
	Quantity    uint64
}

// ProductApproved — бизнес-событие, возникающее при одобрении товара.
type ProductApproved struct {
	ModeratorID string
	Reason      string
}

// ProductRejected — бизнес-событие, возникающее при отклонении товара.
type ProductRejected struct {
	ModeratorID string
	Reason      string
}

// ProductAutoApproved — бизнес-событие, возникающее при автоматическом
// одобрении товара.
type ProductAutoApproved struct {
	Reason string
}

// ProductDeleted — бизнес-событие, возникающее при удалении товара.
type ProductDeleted struct {
	Reason string
}

// ProductRestored — бизнес-событие, возникающее при восстановлении товара.
type ProductRestored struct{}

// ProductPriceChanged — бизнес-событие, возникающее при изменении цены.
type ProductPriceChanged struct {
	Price uint64
}

// ProductQuantityChanged — бизнес-событие, возникающее при изменении
// количества на складе.
type ProductQuantityChanged struct {
	Quantity uint64
}

// ProductBlocked — бизнес-событие, возникающее при блокировке товара.
type ProductBlocked struct {
	ModeratorID string
	Reason      string
}

// ProductUnblocked — бизнес-событие, возникающее при разблокировке товара.
type ProductUnblocked struct {
	ModeratorID string
}
