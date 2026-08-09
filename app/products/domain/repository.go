package domain

import "context"

// ProductRepository — интерфейс репозитория агрегата Product.
type ProductRepository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, product *Product) error
}
