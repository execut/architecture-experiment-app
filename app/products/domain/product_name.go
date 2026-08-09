package domain

import "strings"

// ProductName — VO имени продукта. Инкапсулирует нормализованное имя (лишние пробелы убираются).
type ProductName struct {
	value string
}

func NewProductName(name string) (ProductName, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return ProductName{}, ErrProductNameRequired
	}

	return ProductName{value: name}, nil
}

func (n ProductName) Value() string {
	return n.value
}
