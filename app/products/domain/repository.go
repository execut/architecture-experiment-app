package domain

import "context"

type ProductHistoryRow struct {
	ID              string
	Event           string
	Name            string
	ModeratorID     string
	ApproveReason   string
	RejectionReason string
	Price           uint64
	Quantity        uint64
	Reason          string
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

type Repository interface {
	Load(ctx context.Context, product *Product) error
	Save(ctx context.Context, product *Product) error
	GetHistory(ctx context.Context, id string, eventType, dateFrom, dateTo string) ([]ProductHistoryRow, error)
	ListPending(ctx context.Context, page, limit uint64) ([]Product, error)
	ListRejected(ctx context.Context) ([]Product, error)
	ListFiltered(ctx context.Context, status ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder string, createdFrom, createdTo string) ([]Product, error)
	ListSearch(ctx context.Context, query string, searchIn string) ([]Product, error)
	ModerationStatistics(ctx context.Context, dateFrom, dateTo string) (ModerationStats, error)
	ExistsByIdempotencyKey(ctx context.Context, key string) (bool, error)
}
