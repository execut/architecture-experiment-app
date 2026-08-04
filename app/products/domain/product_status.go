package domain

// ProductStatus — статус модерации товара.
type ProductStatus string

const (
    StatusPending  ProductStatus = "pending"
    StatusApproved ProductStatus = "approved"
    StatusRejected ProductStatus = "rejected"
    StatusDeleted  ProductStatus = "deleted"
    StatusBlocked  ProductStatus = "blocked"
)

func (s ProductStatus) String() string {
    return string(s)
}
