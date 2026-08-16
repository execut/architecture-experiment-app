package domain

import (
    "strings"
    "unicode"
    "unicode/utf8"
)

const maxProductNameLength = 200

type ProductName struct {
    value string
}

func NewProductName(value string) (ProductName, error) {
    normalized := strings.Join(strings.Fields(value), " ")
    if normalized == "" {
        return ProductName{}, ErrProductNameRequired
    }
    if utf8.RuneCountInString(normalized) > maxProductNameLength {
        return ProductName{}, ErrProductNameTooLong
    }
    if !hasValidNameChars(normalized) {
        return ProductName{}, ErrProductNameInvalidChars
    }

    return ProductName{value: normalized}, nil
}

func hasValidNameChars(s string) bool {
    for _, r := range s {
        if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) || r == '-' {
            continue
        }

        return false
    }

    return true
}

func (n ProductName) Value() string {
    return n.value
}
