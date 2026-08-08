package domain

import "errors"

var ErrInvalidApproveReason = errors.New("invalid approve reason")

type ApproveReason string

const (
    ApproveReasonModerator ApproveReason = "Moderator"
    ApproveReasonAuto      ApproveReason = "Auto"
)

func NewApproveReason(value string) (ApproveReason, error) {
    switch ApproveReason(value) {
    case ApproveReasonModerator, ApproveReasonAuto:
        return ApproveReason(value), nil
    default:
        return "", ErrInvalidApproveReason
    }
}
