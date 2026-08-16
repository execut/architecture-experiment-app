package domain

type ProductDescription struct {
    value string
}

func NewProductDescription(value string) ProductDescription {
    return ProductDescription{value: value}
}

func (d ProductDescription) Value() string {
    return d.value
}
