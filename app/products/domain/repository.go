package domain

import "context"

type Repository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, id ProductID) (*Product, error)
    History(ctx context.Context, id ProductID, eventType, dateFrom, dateTo string) ([]ProductHistoryRow, error)
    PendingProducts(ctx context.Context, page, limit uint64) ([]*Product, error)
    RejectedProducts(ctx context.Context) ([]*Product, error)
    ListProducts(ctx context.Context, status ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder, createdFrom, createdTo string) ([]*Product, error)
    SearchProducts(ctx context.Context, query, searchIn string) ([]*Product, error)
    ModerationStatistics(ctx context.Context, dateFrom, dateTo string) (ModerationStats, error)
}
