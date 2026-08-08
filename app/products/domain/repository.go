package domain

import "context"

type ProductRepository interface {
    Create(ctx context.Context, product *Product) error
    Get(ctx context.Context, id string) (*Product, error)
    Update(ctx context.Context, product *Product, expectedVersion int) error
    LoadEvents(ctx context.Context, productID string) ([]ProductEvent, error)
}
