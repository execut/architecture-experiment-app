package domain

// ProductQuantity — VO количества товара на складе. Нулевое количество допустимо.
type ProductQuantity struct {
	value uint64
}

func NewProductQuantity(quantity uint64) ProductQuantity {
	return ProductQuantity{value: quantity}
}

func (q ProductQuantity) Value() uint64 {
	return q.value
}
