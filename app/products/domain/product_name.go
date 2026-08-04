package domain

import (
    "strings"
    "unicode"
    "unicode/utf8"
)

const maxProductNameLength = 200

// ProductName — VO названия товара.
type ProductName struct {
    value string
}

func NewProductName(value string) (ProductName, error) {
    normalized := normalizeSpaces(value)
    if normalized == "" {
        return ProductName{}, ErrProductNameRequired
    }

    if utf8.RuneCountInString(normalized) > maxProductNameLength {
        return ProductName{}, ErrProductNameTooLong
    }

    if !isValidName(normalized) {
        return ProductName{}, ErrProductNameInvalidChars
    }

    return ProductName{value: normalized}, nil
}

func (n ProductName) Value() string {
    return n.value
}

func normalizeSpaces(value string) string {
    return strings.Join(strings.Fields(value), " ")
}

func isValidName(value string) bool {
    for _, r := range value {
        if unicode.IsControl(r) {
            return false
        }
    }

    return true
}
