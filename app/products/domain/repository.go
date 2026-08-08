package domain

import "context"

type Repository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, productID ProductID) (*Product, error)
    History(ctx context.Context, productID ProductID, eventType, dateFrom, dateTo string) ([]HistoryRecord, error)
    List(ctx context.Context, filter ListFilter) ([]*Product, error)
    ListPending(ctx context.Context) ([]*Product, error)
    ListRejected(ctx context.Context) ([]*Product, error)
    Search(ctx context.Context, query, searchIn string) ([]*Product, error)
    ModerationStats(ctx context.Context, dateFrom, dateTo string) (ModerationStats, error)
}

type ModerationStats struct {
    PeriodStart   string
    PeriodEnd     string
    TotalCreated  uint64
    TotalApproved uint64
    TotalRejected uint64
    ByModerator   []ModeratorStat
}

type ModeratorStat struct {
    ModeratorID    string
    TotalApproved  uint64
    TotalRejected  uint64
    AvgTimeSeconds float64
}

type ListFilter struct {
    Status    ProductStatus
    Category  string
    PriceFrom uint64
    PriceTo   uint64
    SortBy    string
    SortOrder string
    Page      uint64
    Limit     uint64
    CreatedFrom string
    CreatedTo   string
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
    Reason          string
}
