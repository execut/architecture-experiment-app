package domain

import "context"

// ProductHistoryRow — строка истории товара.
type ProductHistoryRow struct {
    ID              string
    Event           string
    ModeratorID     string
    Name            string
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
    Price           uint64
    Quantity        uint64
    Reason          string
}

// ModerationStats — статистика модерации за период.
type ModerationStats struct {
    PeriodStart   string
    PeriodEnd     string
    TotalCreated  uint64
    TotalApproved uint64
    TotalRejected uint64
    ByModerator   []ModeratorStat
}

// ModeratorStat — статистика по одному модератору.
type ModeratorStat struct {
    ModeratorID    string
    TotalApproved  uint64
    TotalRejected  uint64
    AvgTimeSeconds float64
}

// ProductRepository — интерфейс репозитория агрегата Product.
type ProductRepository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, product *Product) error
    History(ctx context.Context, id ProductID, eventType string, dateFrom string, dateTo string) ([]ProductHistoryRow, error)
    PendingProducts(ctx context.Context, limit int, offset int) ([]*Product, error)
    RejectedProducts(ctx context.Context) ([]*Product, error)
    ListProducts(ctx context.Context, status ProductStatus, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]*Product, error)
    SearchProducts(ctx context.Context, query string, searchIn string) ([]*Product, error)
    ModerationStatistics(ctx context.Context, dateFrom string, dateTo string) (ModerationStats, error)
    ExistsByIdempotencyKey(ctx context.Context, key string) (bool, error)
    CountRejections(ctx context.Context, id ProductID) (int, error)
}
