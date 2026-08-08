package domain

import "context"

type Repository interface {
	Save(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, productID string) (*Product, error)
	Update(ctx context.Context, product *Product) error
	History(ctx context.Context, productID string) ([]HistoryRow, error)
	ListPending(ctx context.Context) ([]*Product, error)
	ListRejected(ctx context.Context) ([]*Product, error)
	List(ctx context.Context, status ProductStatus, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string) ([]*Product, error)
	Search(ctx context.Context, query string) ([]*Product, error)
}
