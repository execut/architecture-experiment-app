package domain

// LowStockThreshold — VO порогового значения остатка товара.
type LowStockThreshold struct {
    value uint64
}

func NewLowStockThreshold(value uint64) (LowStockThreshold, error) {
    return LowStockThreshold{value: value}, nil
}

func (t LowStockThreshold) Value() uint64 {
    return t.value
}
