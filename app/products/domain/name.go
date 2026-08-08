package domain

import (
    "encoding/json"
    "errors"
    "strings"
)

var ErrProductNameRequired = errors.New("product name is required")

type Name struct {
    value string
}

func NewName(value string) (Name, error) {
    normalized := strings.Join(strings.Fields(value), " ")
    if normalized == "" {
        return Name{}, ErrProductNameRequired
    }

    return Name{value: normalized}, nil
}

func (n Name) String() string {
    return n.value
}

func (n Name) MarshalJSON() ([]byte, error) {
    return json.Marshal(n.value)
}
