package domain

type ModerationStats struct {
    PeriodStart   string
    PeriodEnd     string
    TotalCreated  uint64
    TotalApproved uint64
    TotalRejected uint64
}
