package domain

import "encoding/json"

// RejectionReason — VO причины отклонения товара.
type RejectionReason string

const RejectionReasonModerator RejectionReason = "Moderator"

func (r RejectionReason) String() string {
	return string(r)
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
