package domain

import "errors"

var ErrInvalidRejectionReason = errors.New("invalid rejection reason")

type RejectionReason string

const (
    RejectionReasonModerator RejectionReason = "Moderator"
    RejectionReasonAuto      RejectionReason = "Auto"
)

func NewRejectionReason(value string) (RejectionReason, error) {
    switch RejectionReason(value) {
    case RejectionReasonModerator, RejectionReasonAuto:
        return RejectionReason(value), nil
    default:
        return "", ErrInvalidRejectionReason
    }
}
