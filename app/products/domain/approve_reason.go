package domain

import "encoding/json"

// ApproveReason — VO причины одобрения товара.
type ApproveReason string

const (
	ApproveReasonModerator ApproveReason = "Moderator"
	ApproveReasonAuto      ApproveReason = "Auto"
)

func (r ApproveReason) String() string {
	return string(r)
}

func (r ApproveReason) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

func (r *ApproveReason) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	*r = ApproveReason(value)

	return nil
}
