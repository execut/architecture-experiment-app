package domain

type ModeratorStat struct {
    ModeratorID    string
    TotalApproved  uint64
    TotalRejected  uint64
    AvgTimeSeconds float64
}

type ModerationStats struct {
    PeriodStart   string
    PeriodEnd     string
    TotalCreated  uint64
    TotalApproved uint64
    TotalRejected uint64
    ByModerator   []ModeratorStat
}
