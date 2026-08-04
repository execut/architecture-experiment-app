package domain

// ApproveReason — VO причины одобрения товара.
type ApproveReason struct {
    value string
}

func NewApproveReason(value string) (ApproveReason, error) {
    return ApproveReason{value: value}, nil
}

func (r ApproveReason) Value() string {
    return r.value
}
