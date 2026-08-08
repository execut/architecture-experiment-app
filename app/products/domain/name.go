package domain

import (
    "encoding/json"
    "errors"
)

var ErrProductNameRequired = errors.New("product name is required")

type Name struct {
    value string
}

func NewName(value string) (Name, error) {
    if value == "" {
        return Name{}, ErrProductNameRequired
    }

    return Name{value: value}, nil
}

func (n Name) String() string {
    return n.value
}

func (n Name) MarshalJSON() ([]byte, error) {
    return json.Marshal(n.value)
}
