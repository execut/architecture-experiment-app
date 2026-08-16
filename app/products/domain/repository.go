package domain

import (
    "context"

    events "architecture-bricks/pkg/optimistic-locking/business-events/domain"
)

// ProductRepository — интерфейс хранилища агрегата Product.
type ProductRepository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, id string) (*Product, error)
    LoadHistory(ctx context.Context, id string) ([]events.Event, error)
}
