package domain

import "context"

type Repository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, productID ProductID) (*Product, error)
    History(ctx context.Context, productID ProductID) ([]HistoryRecord, error)
}

type HistoryRecord struct {
    Event           string
    Name            Name
    ApproveReason   ApproveReason
    RejectionReason RejectionReason
}
