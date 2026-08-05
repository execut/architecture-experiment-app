package domain

import "context"

type Repository interface {
    Create(ctx context.Context, product *Product) error
    GetByID(ctx context.Context, id string) (*Product, error)
    Update(ctx context.Context, product *Product) error
    GetHistory(ctx context.Context, productID string, eventType EventType, dateFrom, dateTo string) ([]Event, error)
    ListPending(ctx context.Context, page, limit uint64) ([]Product, error)
    ListRejected(ctx context.Context) ([]Product, error)
    ListByStatus(ctx context.Context, status ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder, createdFrom, createdTo string) ([]Product, error)
    SearchByName(ctx context.Context, query, searchIn string) ([]Product, error)
    CountPendingByUser(ctx context.Context, userID string) (uint64, error)
    ModerationStats(ctx context.Context, from, to string) (created, approved, rejected uint64, err error)
    ModerationStatsByModerator(ctx context.Context, from, to string) ([]ModeratorStat, error)
}

type ModeratorStat struct {
    ModeratorID   string
    TotalApproved uint64
    TotalRejected uint64
}
