package domain

// HistoryRow — строка истории действий с товаром.
type HistoryRow struct {
    Event           string
    Name            string
    ApproveReason   string
    RejectionReason string
    ModeratorID     string
}
