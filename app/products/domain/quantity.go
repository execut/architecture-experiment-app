package domain

import "encoding/json"

type Quantity struct {
    value uint64
}

func NewQuantity(value uint64) (Quantity, error) {
    return Quantity{value: value}, nil
}

func (q Quantity) Value() uint64 {
    return q.value
}

func (q Quantity) MarshalJSON() ([]byte, error) {
    return json.Marshal(q.value)
}
