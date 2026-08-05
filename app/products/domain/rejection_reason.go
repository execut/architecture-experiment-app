package domain

import "unicode/utf8"

const (
	minRejectReasonLength       = 10
	minSecondRejectReasonLength = 50
)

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

// NewAutoRejectionReason возвращает причину автоматического отклонения.
func NewAutoRejectionReason() RejectionReason {
	return RejectionReason{value: "Auto"}
}

// NewSecondRejectionReason создаёт причину повторного отклонения (не короче 50 символов).
func NewSecondRejectionReason(value string) (RejectionReason, error) {
	if value == "" {
		return RejectionReason{}, ErrRejectReasonRequired
	}

	if utf8.RuneCountInString(value) < minSecondRejectReasonLength {
		return RejectionReason{}, ErrSecondRejectReasonTooShort
	}

	return RejectionReason{value: value}, nil
}

func (r RejectionReason) Value() string {
	return r.value
}
