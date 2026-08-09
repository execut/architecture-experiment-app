package domain

import (
	"encoding/json"
	"errors"
)

var ErrRejectReasonRequired = errors.New("reject reason is required")
var ErrRejectReasonTooShort = errors.New("reject reason must be at least 10 characters")

const minRejectionReasonLength = 10

// RejectionReason — VO причины отклонения товара.
type RejectionReason string

const RejectionReasonModerator RejectionReason = "Moderator"

func (r RejectionReason) String() string {
	return string(r)
}

// ValidateRejectionReason проверяет, что причина отклонения задана и не короче минимума.
func ValidateRejectionReason(reason RejectionReason) error {
	if reason == "" {
		return ErrRejectReasonRequired
	}
	if len([]rune(reason.String())) < minRejectionReasonLength {
		return ErrRejectReasonTooShort
	}

	return nil
}

func (r RejectionReason) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

func (r *RejectionReason) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	*r = RejectionReason(value)

	return nil
}
