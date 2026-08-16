package domain

type ProductHistoryRow struct {
    ID            string
    Event         ProductEvent
    Name          string
    ApproveReason ProductApproveReason
}
