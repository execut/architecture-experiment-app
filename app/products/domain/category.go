package domain

import "encoding/json"

type Category struct {
    value string
}

func NewCategory(value string) (Category, error) {
    return Category{value: value}, nil
}

func (c Category) String() string {
    return c.value
}

func (c Category) MarshalJSON() ([]byte, error) {
    return json.Marshal(c.value)
}
