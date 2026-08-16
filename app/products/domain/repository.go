package domain

import (
    "context"

    events "architecture-bricks/pkg/optimistic-locking/business-events/domain"
)

// HistoryRecord — запись истории: идентификатор события и само событие.
type HistoryRecord struct {
    ID    string
    Event events.Event
}

// ModeratorStat — статистика по одному модератору.
type ModeratorStat struct {
    ModeratorID    string
    TotalApproved  uint64
    TotalRejected  uint64
    AvgTimeSeconds float64
}

// Stats — статистика модерации за период.
type Stats struct {
    PeriodStart   string
    PeriodEnd     string
    TotalCreated  uint64
    TotalApproved uint64
    TotalRejected uint64
    ByModerator   []ModeratorStat
}

// ProductRepository — интерфейс хранилища агрегата Product.
type ProductRepository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, id string) (*Product, error)
    LoadTimestamps(ctx context.Context, id string) (createdAt, updatedAt string, err error)
    ExistsByKey(ctx context.Context, key string) (bool, error)
    LoadHistory(ctx context.Context, id, dateFrom, dateTo string) ([]HistoryRecord, error)
    ListPending(ctx context.Context, page, limit uint64) ([]*Product, error)
    ListRejected(ctx context.Context) ([]*Product, error)
    ListFiltered(ctx context.Context, status ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder, createdFrom, createdTo string) ([]*Product, error)
    SearchByName(ctx context.Context, query, searchIn string) ([]*Product, error)
    Statistics(ctx context.Context, dateFrom, dateTo string) (Stats, error)
}
