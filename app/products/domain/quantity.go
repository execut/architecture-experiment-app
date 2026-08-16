package domain

type ProductQuantity struct {
    value uint64
}

func NewProductQuantity(value uint64) ProductQuantity {
    return ProductQuantity{value: value}
}

func (q ProductQuantity) Value() uint64 {
    return q.value
}
