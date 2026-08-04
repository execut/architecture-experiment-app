package domain

const maxProductPrice = uint64(10000000)

// Price — VO цены товара.
type Price struct {
	value uint64
}

func NewPrice(value uint64) (Price, error) {
	if value > maxProductPrice {
		return Price{}, ErrProductPriceExceeded
	}

	return Price{value: value}, nil
}

func (p Price) Value() uint64 {
	return p.value
}
