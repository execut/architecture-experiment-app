package domain

import "context"

type Repository interface {
    Save(ctx context.Context, product *Product) error
    Load(ctx context.Context, product *Product) error
    History(ctx context.Context, productID string, eventType string, dateFrom string, dateTo string) ([]HistoryRow, error)
    Pending(ctx context.Context, page uint64, limit uint64) ([]*Product, error)
    Rejected(ctx context.Context) ([]*Product, error)
    List(ctx context.Context, status string, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]*Product, error)
    Search(ctx context.Context, query string, searchIn string) ([]*Product, error)
    ModerationStatistics(ctx context.Context, dateFrom string, dateTo string) (ModerationStats, error)
    Timestamps(ctx context.Context, productID string) (string, string, error)
    ExistsByKey(ctx context.Context, idempotencyKey string) (bool, error)
}

type ModerationStats struct {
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

type HistoryRow struct {
    ID              string
    Event           string
    Name            string
    ModeratorID     string
    ApproveReason   string
    RejectionReason string
    Quantity        uint64
    Price           uint64
    Reason          string
}
