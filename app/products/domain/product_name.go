package domain

import "strings"

// ProductName — VO названия товара.
type ProductName struct {
    value string
}

func NewProductName(value string) (ProductName, error) {
    normalized := normalizeSpaces(value)
    if normalized == "" {
        return ProductName{}, ErrProductNameRequired
    }

    return ProductName{value: normalized}, nil
}

func (n ProductName) Value() string {
    return n.value
}

func normalizeSpaces(value string) string {
    return strings.Join(strings.Fields(value), " ")
}
