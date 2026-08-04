package domain

// Description — VO описания товара.
type Description struct {
    value string
}

func NewDescription(value string) (Description, error) {
    return Description{value: value}, nil
}

func (d Description) Value() string {
    return d.value
}
