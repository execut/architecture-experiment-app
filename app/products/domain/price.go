package domain

import (
	"encoding/json"
	"errors"
)

var ErrProductPriceExceeded = errors.New("product price exceeds maximum")

// MaxProductPrice — максимально допустимая цена товара.
const MaxProductPrice = 10_000_000

// Price — VO цены товара.
type Price struct {
	value uint64
}

func NewPrice(value uint64) Price {
	return Price{value: value}
}

func (p Price) Value() uint64 {
	return p.value
}

// ValidatePrice проверяет, что цена не превышает максимально допустимую.
func ValidatePrice(price Price) error {
	if price.Value() > MaxProductPrice {
		return ErrProductPriceExceeded
	}

	return nil
}

func (p Price) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.value)
}

func (p *Price) UnmarshalJSON(data []byte) error {
	var value uint64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	p.value = value

	return nil
}
