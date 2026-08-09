package domain

// Category — VO категории товара.
type Category string

func (c Category) String() string {
	return string(c)
}
