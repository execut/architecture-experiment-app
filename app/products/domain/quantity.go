package domain

import "encoding/json"

// Quantity — VO количества товара на складе.
type Quantity struct {
	value uint64
}

func NewQuantity(value uint64) Quantity {
	return Quantity{value: value}
}

func (q Quantity) Value() uint64 {
	return q.value
}

func (q Quantity) MarshalJSON() ([]byte, error) {
	return json.Marshal(q.value)
}

func (q *Quantity) UnmarshalJSON(data []byte) error {
	var value uint64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	q.value = value

	return nil
}
