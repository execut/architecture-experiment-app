package domain

import "context"

type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	FindByID(ctx context.Context, id string) (*Product, error)
	Update(ctx context.Context, product *Product) error
	ListByStatus(ctx context.Context, status string) ([]*Product, error)
	ListByStatusPaged(ctx context.Context, status string, limit, offset uint64) ([]*Product, error)
	ListAll(ctx context.Context) ([]*Product, error)
	ListFiltered(ctx context.Context, status, category string, priceFrom, priceTo uint64, sortBy, sortOrder string, createdFrom, createdTo string) ([]*Product, error)
	Search(ctx context.Context, query, searchIn string) ([]*Product, error)
	SaveEvent(ctx context.Context, productID string, event *Event) error
	ListEvents(ctx context.Context, productID, eventType, dateFrom, dateTo string) ([]*Event, error)
	ModerationStatistics(ctx context.Context, dateFrom, dateTo string) (ModerationStats, error)
}
