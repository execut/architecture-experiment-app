package domain

import "context"

type Repository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, productID ProductID) (*Product, error)
    History(ctx context.Context, productID ProductID) ([]HistoryRecord, error)
    List(ctx context.Context, status ProductStatus, category string) ([]*Product, error)
    ListPending(ctx context.Context) ([]*Product, error)
    ListRejected(ctx context.Context) ([]*Product, error)
    Search(ctx context.Context, query string) ([]*Product, error)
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
