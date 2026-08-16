package domain

import (
	"context"
	"time"
)

// ModeratorStat — статистика по модератору.
type ModeratorStat struct {
	ModeratorID   string
	TotalApproved uint64
	TotalRejected uint64
}

// ModerationStats — статистика модерации за период.
type ModerationStats struct {
	TotalCreated  uint64
	TotalApproved uint64
	TotalRejected uint64
	ByModerator   []ModeratorStat
}

// ProductRepository — интерфейс для сохранения и загрузки товара.
type ProductRepository interface {
	Create(ctx context.Context, product *Product, events []Event) error
	Get(ctx context.Context, id string) (*Product, error)
	Update(ctx context.Context, product *Product, events []Event) error
	ListEvents(ctx context.Context, productID string, eventType string, dateFrom string, dateTo string) ([]Event, error)
	ListByStatus(ctx context.Context, status string, limit uint64, offset uint64) ([]*Product, error)
	ListAll(ctx context.Context) ([]*Product, error)
	List(ctx context.Context, status string, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]*Product, error)
	Search(ctx context.Context, query string, searchIn string) ([]*Product, error)
	ModerationStats(ctx context.Context, dateFrom time.Time, dateTo time.Time) (ModerationStats, error)
}
