package domain

import "context"

type Repository interface {
	Save(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, productID string) (*Product, error)
	Update(ctx context.Context, product *Product) error
	History(ctx context.Context, productID string, eventType ProductEvent, dateFrom string, dateTo string) ([]HistoryRow, error)
	ListPending(ctx context.Context, page uint64, limit uint64) ([]*Product, error)
	ListRejected(ctx context.Context) ([]*Product, error)
	List(ctx context.Context, status ProductStatus, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]*Product, error)
	Search(ctx context.Context, query string, searchIn string) ([]*Product, error)
	Statistics(ctx context.Context, dateFrom string, dateTo string) (ModerationStats, error)
	CountRejections(ctx context.Context, productID string) (int, error)
}

type ModerationStats struct {
	TotalCreated  uint64
	TotalApproved uint64
	TotalRejected uint64
	ByModerator   []ModeratorStat
}

type ModeratorStat struct {
	ModeratorID   string
	TotalApproved uint64
	TotalRejected uint64
}
