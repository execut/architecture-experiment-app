package domain

// ProductCreated — бизнес-событие, возникающее при создании товара.
type ProductCreated struct {
	UserID string
	Name   string
}

// ProductUpdated — бизнес-событие, возникающее при обновлении товара.
type ProductUpdated struct {
	Name string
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
