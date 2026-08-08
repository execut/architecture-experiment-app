package domain

// ModerationStats — статистика модерации за период.
type ModerationStats struct {
	TotalCreated  uint64
	TotalApproved uint64
	TotalRejected uint64
	ByModerator   []ModeratorStat
}

// ModeratorStat — статистика модерации по модератору.
type ModeratorStat struct {
	ModeratorID    string
	TotalApproved  uint64
	TotalRejected  uint64
	AvgTimeSeconds float64
}
