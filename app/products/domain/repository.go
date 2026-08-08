package domain

import "context"

type Repository interface {
	Save(ctx context.Context, product *Product) error
	Load(ctx context.Context, product *Product) error
	LoadHistory(ctx context.Context, productID string) ([]ProductHistoryItem, error)
}
