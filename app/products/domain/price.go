package domain

// Price — VO цены товара.
type Price struct {
    value uint64
}

func NewPrice(value uint64) (Price, error) {
    return Price{value: value}, nil
}

func (p Price) Value() uint64 {
    return p.value
}
