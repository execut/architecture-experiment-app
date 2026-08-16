package domain

type ProductRejectionReason string

const (
    ProductRejectionReasonModerator ProductRejectionReason = "Moderator"
    ProductRejectionReasonAuto      ProductRejectionReason = "Auto"
)
