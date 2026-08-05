package domain

import "context"

// ProductFilter — параметры фильтрации списка товаров.
type ProductFilter struct {
    Status    string
    Category  string
    PriceFrom uint64
    PriceTo   uint64
    SortBy    string
    SortOrder string
    CreatedFrom string
    CreatedTo   string
}

// ModerationStats — статистика модерации за период.
type ModerationStats struct {
    TotalCreated  uint64
    TotalApproved uint64
    TotalRejected uint64
    ByModerator   []ModeratorStat
}

// ModeratorStat — статистика по конкретному модератору.
type ModeratorStat struct {
    ModeratorID    string
    TotalApproved  uint64
    TotalRejected  uint64
}

// Repository — интерфейс для загрузки и сохранения агрегата Product.
type Repository interface {
    Load(ctx context.Context, product *Product) error
    Save(ctx context.Context, product *Product) error
    LoadHistory(ctx context.Context, productID, eventType, dateFrom, dateTo string) ([]HistoryEntry, error)
    PendingProducts(ctx context.Context, page, limit uint64) ([]Product, error)
    RejectedProducts(ctx context.Context) ([]Product, error)
    ListProducts(ctx context.Context, filter ProductFilter) ([]Product, error)
    SearchProducts(ctx context.Context, query, searchIn string) ([]Product, error)
    ModerationStatistics(ctx context.Context, dateFrom, dateTo string) (ModerationStats, error)
    CountPendingByUser(ctx context.Context, userID string) (uint64, error)
}
