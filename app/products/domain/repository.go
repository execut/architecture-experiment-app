package domain

import "context"

// ProductListParams — параметры фильтрации и сортировки списка товаров.
type ProductListParams struct {
    Status    ProductStatus
    Category  string
    PriceFrom uint64
    PriceTo   uint64
    SortBy    string
    SortOrder string
}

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
    List(ctx context.Context, params ProductListParams) ([]*Product, error)
    SearchByName(ctx context.Context, query string) ([]*Product, error)
}
