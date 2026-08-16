package domain

type ProductApproveReason string

const (
    ProductApproveReasonModerator ProductApproveReason = "Moderator"
    ProductApproveReasonAuto      ProductApproveReason = "Auto"
)
