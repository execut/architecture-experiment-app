package domain

import "unicode/utf8"

const minRejectReasonLength = 10

// RejectionReason — VO причины отклонения товара.
type RejectionReason struct {
	value string
}

func NewRejectionReason(value string) (RejectionReason, error) {
	if value == "" {
		return RejectionReason{}, ErrRejectReasonRequired
	}

	if utf8.RuneCountInString(value) < minRejectReasonLength {
		return RejectionReason{}, ErrRejectReasonTooShort
	}

	return RejectionReason{value: value}, nil
}

func NewModeratorRejectionReason() RejectionReason {
	return RejectionReason{value: "Moderator"}
}

func (r RejectionReason) Value() string {
	return r.value
}
