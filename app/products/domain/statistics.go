package domain

// ModerationStats — статистика модерации за период.
type ModerationStats struct {
	TotalCreated  uint64
	TotalApproved uint64
	TotalRejected uint64
}
