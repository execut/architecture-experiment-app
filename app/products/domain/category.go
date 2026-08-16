package domain

type ProductCategory struct {
    value string
}

func NewProductCategory(value string) ProductCategory {
    return ProductCategory{value: value}
}

func (c ProductCategory) Value() string {
    return c.value
}
