package domain

type ProductHistoryItem struct {
	ID              string
	Event           string
	ModeratorID     string
	Name            string
	ApproveReason   ProductApproveReason
	RejectionReason ProductRejectionReason
	Price           uint64
	Quantity        uint64
	Category        string
	Reason          string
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
