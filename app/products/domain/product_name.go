package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxProductNameLength = 200

// ProductName — VO имени продукта. Инкапсулирует нормализованное имя (лишние пробелы убираются).
type ProductName struct {
	value string
}

func NewProductName(name string) (ProductName, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return ProductName{}, ErrProductNameRequired
	}

	if utf8.RuneCountInString(name) > maxProductNameLength {
		return ProductName{}, ErrProductNameTooLong
	}

	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) || r == '-' || r == '_' || r == '.' {
			continue
		}

		return ProductName{}, ErrProductNameInvalidChars
	}

	return ProductName{value: name}, nil
}

func (n ProductName) Value() string {
	return n.value
}
