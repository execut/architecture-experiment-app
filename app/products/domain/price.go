package domain

const maxProductPrice = 10_000_000
const maxAutoApprovePrice = 5_000

type ProductPrice struct {
    value uint64
}

func NewProductPrice(value uint64) ProductPrice {
    return ProductPrice{value: value}
}

func (p ProductPrice) Value() uint64 {
    return p.value
}
