package domain

const maxProductPrice = 10_000_000

// ProductPrice — VO цены продукта. Нулевая цена допустима, но не выше maxProductPrice.
type ProductPrice struct {
	value uint64
}

func NewProductPrice(price uint64) (ProductPrice, error) {
	if price > maxProductPrice {
		return ProductPrice{}, ErrProductPriceExceeded
	}

	return ProductPrice{value: price}, nil
}

func (p ProductPrice) Value() uint64 {
	return p.value
}
