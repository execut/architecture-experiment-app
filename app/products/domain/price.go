package domain

import (
    "encoding/json"
    "errors"
)

var ErrProductPriceExceeded = errors.New("product price exceeds maximum")

const maxPrice = 10000000

type Price struct {
    value uint64
}

func NewPrice(value uint64) (Price, error) {
    if value > maxPrice {
        return Price{}, ErrProductPriceExceeded
    }

    return Price{value: value}, nil
}

func (p Price) Value() uint64 {
    return p.value
}

func (p Price) MarshalJSON() ([]byte, error) {
    return json.Marshal(p.value)
}
