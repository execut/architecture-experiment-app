package domain

type ProductName struct {
    value string
}

func NewProductName(value string) (ProductName, error) {
    if value == "" {
        return ProductName{}, ErrProductNameRequired
    }

    return ProductName{value: value}, nil
}

func (n ProductName) Value() string {
    return n.value
}
