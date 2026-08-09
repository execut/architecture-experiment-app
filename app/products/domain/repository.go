package domain

import "context"

type ProductRepository interface {
    Create(ctx context.Context, product *Product) error
    Get(ctx context.Context, id string) (*Product, error)
    Update(ctx context.Context, product *Product, expectedVersion int) error
    AddEvent(ctx context.Context, productID string, event ProductEventType, payload map[string]string) error
    LoadEvents(ctx context.Context, productID string, eventType ProductEventType, dateFrom string, dateTo string) ([]ProductEvent, error)
    ListByStatus(ctx context.Context, status ProductStatus) ([]Product, error)
    ListByStatusWithPagination(ctx context.Context, status ProductStatus, page uint64, limit uint64) ([]Product, error)
    List(ctx context.Context, status ProductStatus, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]Product, error)
    SearchByName(ctx context.Context, query string) ([]Product, error)
    Search(ctx context.Context, query string, searchIn string) ([]Product, error)
    ModerationStats(ctx context.Context, dateFrom string, dateTo string) (ModerationStats, error)
}

type ModerationStats struct {
    TotalCreated  uint64
    TotalApproved uint64
    TotalRejected uint64
    ByModerator   []ModeratorStat
}

type ModeratorStat struct {
    ModeratorID    string
    TotalApproved  uint64
    TotalRejected  uint64
}
