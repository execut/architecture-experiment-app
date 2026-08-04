package domain

// RejectionReason — VO причины отклонения товара.
type RejectionReason struct {
    value string
}

func NewRejectionReason(value string) (RejectionReason, error) {
    return RejectionReason{value: value}, nil
}

func (r RejectionReason) Value() string {
    return r.value
}
