package domain

import (
    "context"

    events "architecture-bricks/pkg/optimistic-locking/business-events/domain"
)

// HistoryRecord — запись истории: идентификатор события и само событие.
type HistoryRecord struct {
    ID    string
    Event events.Event
}

// ProductRepository — интерфейс хранилища агрегата Product.
type ProductRepository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, id string) (*Product, error)
    LoadHistory(ctx context.Context, id string) ([]HistoryRecord, error)
    ListPending(ctx context.Context) ([]*Product, error)
    ListRejected(ctx context.Context) ([]*Product, error)
    ListFiltered(ctx context.Context, status ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder string) ([]*Product, error)
    SearchByName(ctx context.Context, query string) ([]*Product, error)
}
