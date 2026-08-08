package domain

import "errors"

var ErrInvalidProductStatus = errors.New("invalid product status")

type ProductStatus string

const (
    ProductStatusPending ProductStatus = "pending"
)

func NewProductStatus(value string) (ProductStatus, error) {
    switch ProductStatus(value) {
    case ProductStatusPending:
        return ProductStatus(value), nil
    default:
        return "", ErrInvalidProductStatus
    }
}
