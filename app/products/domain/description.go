package domain

// Description — VO описания товара.
type Description string

func (d Description) String() string {
	return string(d)
}
