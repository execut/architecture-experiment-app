package domain

import "encoding/json"

type Description struct {
    value string
}

func NewDescription(value string) (Description, error) {
    return Description{value: value}, nil
}

func (d Description) String() string {
    return d.value
}

func (d Description) MarshalJSON() ([]byte, error) {
    return json.Marshal(d.value)
}
