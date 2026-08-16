package domain

import "strings"

type ProductName struct {
    value string
}

func NewProductName(value string) (ProductName, error) {
    normalized := strings.Join(strings.Fields(value), " ")
    if normalized == "" {
        return ProductName{}, ErrProductNameRequired
    }

    return ProductName{value: normalized}, nil
}

func (n ProductName) Value() string {
    return n.value
}
