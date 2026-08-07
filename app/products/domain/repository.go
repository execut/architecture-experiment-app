package domain

import "context"

type Repository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, product *Product) error
    History(ctx context.Context, productID string) ([]HistoryRow, error)
}

type HistoryRow struct {
    ID              string
    Event           string
    Name            string
    ModeratorID     string
    ApproveReason   string
    RejectionReason string
}
