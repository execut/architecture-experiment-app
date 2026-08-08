package domain

import "context"

type Repository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, productID ProductID) (*Product, error)
    History(ctx context.Context, productID ProductID) ([]HistoryRecord, error)
    List(ctx context.Context, filter ListFilter) ([]*Product, error)
    ListPending(ctx context.Context) ([]*Product, error)
    ListRejected(ctx context.Context) ([]*Product, error)
    Search(ctx context.Context, query string) ([]*Product, error)
}

type ListFilter struct {
    Status    ProductStatus
    Category  string
    PriceFrom uint64
    PriceTo   uint64
    SortBy    string
    SortOrder string
}

type HistoryRecord struct {
    ID              string
    Event           string
    Name            Name
    ModeratorID     ModeratorID
    ApproveReason   ApproveReason
    RejectionReason RejectionReason
    Price           Price
    Quantity        Quantity
}
