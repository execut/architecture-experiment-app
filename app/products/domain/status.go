package domain

type ProductStatus string

const (
    ProductStatusPending  ProductStatus = "pending"
    ProductStatusApproved ProductStatus = "approved"
    ProductStatusRejected ProductStatus = "rejected"
    ProductStatusDeleted  ProductStatus = "deleted"
    ProductStatusBlocked  ProductStatus = "blocked"
)
