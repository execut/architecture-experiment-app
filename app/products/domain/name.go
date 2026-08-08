package domain

import "errors"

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
