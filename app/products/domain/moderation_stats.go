package domain

// ModerationStats — статистика по модерации за период.
type ModerationStats struct {
	PeriodStart  string
	PeriodEnd    string
	TotalCreated uint64
	TotalApproved uint64
	TotalRejected uint64
	ByModerator  []ModeratorStat
}

// ModeratorStat — статистика по конкретному модератору.
type ModeratorStat struct {
	ModeratorID    string
	TotalApproved  uint64
	TotalRejected  uint64
	AvgTimeSeconds float64
}
