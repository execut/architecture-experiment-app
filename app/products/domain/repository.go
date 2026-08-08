package domain

import "context"

type Repository interface {
	Save(ctx context.Context, product *Product) error
	Load(ctx context.Context, product *Product) error
	LoadHistory(ctx context.Context, productID, eventType, dateFrom, dateTo string) ([]ProductHistoryItem, error)
	Pending(ctx context.Context, page, limit uint64) ([]Product, error)
	Rejected(ctx context.Context) ([]Product, error)
	List(ctx context.Context, status ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder, createdFrom, createdTo string) ([]Product, error)
	Search(ctx context.Context, query, searchIn string) ([]Product, error)
	Statistics(ctx context.Context, dateFrom, dateTo string) (ModerationStats, error)
	LoadTimestamps(ctx context.Context, productID string) (createdAt, updatedAt string, err error)
	ExistsByKey(ctx context.Context, key string) (bool, error)
}
