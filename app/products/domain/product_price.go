package domain

// ProductPrice — VO цены продукта. Нулевая цена допустима.
type ProductPrice struct {
	value uint64
}

func NewProductPrice(price uint64) ProductPrice {
	return ProductPrice{value: price}
}

func (p ProductPrice) Value() uint64 {
	return p.value
}
