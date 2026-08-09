package domain

import "context"

// ProductHistoryRow — строка истории товара.
type ProductHistoryRow struct {
    ID              string
    Event           string
    ModeratorID     string
    Name            string
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
    Price           uint64
    Quantity        uint64
}

// ProductRepository — интерфейс репозитория агрегата Product.
type ProductRepository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, product *Product) error
    History(ctx context.Context, id ProductID) ([]ProductHistoryRow, error)
    PendingProducts(ctx context.Context) ([]*Product, error)
    RejectedProducts(ctx context.Context) ([]*Product, error)
    ListProducts(ctx context.Context, status ProductStatus, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string) ([]*Product, error)
    SearchProducts(ctx context.Context, query string) ([]*Product, error)
}
