package domain

import "encoding/json"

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
