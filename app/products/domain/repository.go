package domain

import "context"

// ProductRepository — интерфейс для сохранения товара.
type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
}
