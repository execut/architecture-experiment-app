package domain

// HistoryRow — строка истории действий с товаром.
type HistoryRow struct {
    ID              string
    Event           string
    Name            string
    ApproveReason   string
    RejectionReason string
	ModeratorID     string
	Quantity        uint64
	Price           uint64
	Reason          string
}
