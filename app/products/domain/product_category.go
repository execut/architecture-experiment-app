package domain

// ProductCategory — VO категории товара.
type ProductCategory struct {
    value string
}

func NewProductCategory(value string) (ProductCategory, error) {
    return ProductCategory{value: value}, nil
}

func (c ProductCategory) Value() string {
    return c.value
}
