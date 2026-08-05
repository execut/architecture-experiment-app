package domain

import "context"

// Repository — интерфейс репозитория агрегата Product.
type Repository interface {
	Create(ctx context.Context, product *Product, idempotencyKey string) error
    Load(ctx context.Context, product *Product) error
    Save(ctx context.Context, product *Product) error
	History(ctx context.Context, productID ProductID, eventType, from, to string) ([]HistoryRow, error)
	ListByStatus(ctx context.Context, status ProductStatus, page, limit uint64) ([]*Product, error)
    List(ctx context.Context, filter ListFilter) ([]*Product, error)
	Search(ctx context.Context, query, searchIn string) ([]*Product, error)
	CountPendingByUser(ctx context.Context, userID UserID) (uint64, error)
	Statistics(ctx context.Context, from, to string) (ModerationStats, error)
}
