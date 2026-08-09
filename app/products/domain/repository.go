package domain

import "context"

// ProductHistoryRow — строка истории товара.
type ProductHistoryRow struct {
    Event         string
    Name          string
    ApproveReason ProductApproveReason
}

// ProductRepository — интерфейс репозитория агрегата Product.
type ProductRepository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, product *Product) error
    History(ctx context.Context, id ProductID) ([]ProductHistoryRow, error)
}
