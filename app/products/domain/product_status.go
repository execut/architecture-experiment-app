package domain

import "errors"

var ErrInvalidProductStatus = errors.New("invalid product status")

type ProductStatus string

const (
    ProductStatusPending  ProductStatus = "pending"
    ProductStatusApproved ProductStatus = "approved"
)

func NewProductStatus(value string) (ProductStatus, error) {
    switch ProductStatus(value) {
    case ProductStatusPending, ProductStatusApproved:
        return ProductStatus(value), nil
    default:
        return "", ErrInvalidProductStatus
    }
}
