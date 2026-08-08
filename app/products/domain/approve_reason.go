package domain

import "errors"

var ErrInvalidApproveReason = errors.New("invalid approve reason")

type ApproveReason string

const (
    ApproveReasonModerator ApproveReason = "Moderator"
    ApproveReasonAuto      ApproveReason = "Auto"
)

func NewApproveReason(value string) (ApproveReason, error) {
    if value == "" {
        return "", ErrInvalidApproveReason
    }

    return ApproveReason(value), nil
}
