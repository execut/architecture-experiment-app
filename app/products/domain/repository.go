package domain

import "context"

// ProductRepository — интерфейс репозитория агрегата Product.
type ProductRepository interface {
    Create(ctx context.Context, product *Product) error
    Get(ctx context.Context, id ProductID) (*Product, error)
    Update(ctx context.Context, product *Product) error
}
