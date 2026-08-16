package domain

type ProductHistoryRow struct {
    ID              string
    Event           ProductEvent
    ModeratorID     string
    Name            string
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
    Price           uint64
    Quantity        uint64
    Reason          string
}
