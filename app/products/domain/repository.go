package domain

import "context"

// ProductHistoryRow — строка истории товара.
type ProductHistoryRow struct {
    ID              string
    Event           string
    Name            string
    ModeratorID     string
    ApproveReason   string
    RejectionReason string
    Price           uint64
    Quantity        uint64
}

// ProductRepository — интерфейс репозитория агрегата Product.
type ProductRepository interface {
    Create(ctx context.Context, product *Product, events ...ProductHistoryRow) error
    Get(ctx context.Context, id ProductID) (*Product, error)
    Update(ctx context.Context, product *Product, events ...ProductHistoryRow) error
    GetHistory(ctx context.Context, id ProductID) ([]ProductHistoryRow, error)
    ListPending(ctx context.Context) ([]*Product, error)
    ListRejected(ctx context.Context) ([]*Product, error)
    List(ctx context.Context, status ProductStatus, category string, priceFrom uint64, priceTo uint64) ([]*Product, error)
    SearchByName(ctx context.Context, query string) ([]*Product, error)
}
