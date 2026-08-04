package domain

// Quantity — VO количества товара на складе.
type Quantity struct {
    value uint64
}

func NewQuantity(value uint64) (Quantity, error) {
    return Quantity{value: value}, nil
}

func (q Quantity) Value() uint64 {
    return q.value
}
