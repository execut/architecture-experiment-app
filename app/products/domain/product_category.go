package domain

import "strings"

// ProductCategory — VO категории продукта. Пустая категория допустима.
type ProductCategory struct {
	value string
}

func NewProductCategory(category string) ProductCategory {
	return ProductCategory{value: strings.TrimSpace(category)}
}

func (c ProductCategory) Value() string {
	return c.value
}
