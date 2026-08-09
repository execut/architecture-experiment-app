package domain

import "context"

// HistoryItem — элемент истории событий товара.
type HistoryItem struct {
	ID              string
	Event           string
	ModeratorID     string
	Name            string
	ApproveReason   string
	RejectionReason string
	Price           uint64
	Quantity        uint64
	Reason          string
}

// ModeratorStat — статистика модератора за период.
type ModeratorStat struct {
	ModeratorID    string
	TotalApproved  uint64
	TotalRejected  uint64
	AvgTimeSeconds float64
}

// ModerationStats — статистика модерации за период.
type ModerationStats struct {
	TotalCreated  uint64
	TotalApproved uint64
	TotalRejected uint64
	ByModerator   []ModeratorStat
}

// Repository — интерфейс репозитория агрегата Product. Загружает и сохраняет
// агрегаты, работая только с доменными структурами.
type Repository interface {
	Load(ctx context.Context, entity *Product) error
	Save(ctx context.Context, entity *Product) error
	History(ctx context.Context, productID, eventType, dateFrom, dateTo string) ([]HistoryItem, error)
	Pending(ctx context.Context, page, limit uint64) ([]Product, error)
	Rejected(ctx context.Context, page, limit uint64) ([]Product, error)
	List(ctx context.Context, status, category string, priceFrom, priceTo uint64, sortBy, sortOrder, createdFrom, createdTo string) ([]Product, error)
	Search(ctx context.Context, query, searchIn string) ([]Product, error)
	Statistics(ctx context.Context, dateFrom, dateTo string) (ModerationStats, error)
}
