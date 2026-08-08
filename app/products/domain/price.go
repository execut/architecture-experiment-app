package domain

import "encoding/json"

type Price struct {
    value uint64
}

func NewPrice(value uint64) (Price, error) {
    return Price{value: value}, nil
}

func (p Price) Value() uint64 {
    return p.value
}

func (p Price) MarshalJSON() ([]byte, error) {
    return json.Marshal(p.value)
}
