package domain

import "errors"

var ErrInvalidProductStatus = errors.New("invalid product status")

type ProductStatus string

const (
    ProductStatusPending  ProductStatus = "pending"
    ProductStatusApproved ProductStatus = "approved"
    ProductStatusRejected ProductStatus = "rejected"
    ProductStatusDeleted  ProductStatus = "deleted"
)

func NewProductStatus(value string) (ProductStatus, error) {
    switch ProductStatus(value) {
    case ProductStatusPending, ProductStatusApproved, ProductStatusRejected, ProductStatusDeleted:
        return ProductStatus(value), nil
    default:
        return "", ErrInvalidProductStatus
    }
}
