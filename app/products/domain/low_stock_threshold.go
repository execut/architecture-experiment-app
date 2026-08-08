package domain

import "encoding/json"

type LowStockThreshold struct {
    value uint64
}

func NewLowStockThreshold(value uint64) (LowStockThreshold, error) {
    return LowStockThreshold{value: value}, nil
}

func (t LowStockThreshold) Value() uint64 {
    return t.value
}

func (t LowStockThreshold) MarshalJSON() ([]byte, error) {
    return json.Marshal(t.value)
}
