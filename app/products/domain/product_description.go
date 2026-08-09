package domain

import "strings"

// ProductDescription — VO описания продукта. Пустое описание допустимо.
type ProductDescription struct {
	value string
}

func NewProductDescription(description string) ProductDescription {
	return ProductDescription{value: strings.TrimSpace(description)}
}

func (d ProductDescription) Value() string {
	return d.value
}
