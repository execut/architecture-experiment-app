package domain

import "context"

// ProductRepository — интерфейс хранилища агрегата Product.
type ProductRepository interface {
    Save(ctx context.Context, product *Product) error
}
