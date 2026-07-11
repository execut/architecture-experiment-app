package contract

import "errors"

var (
	ErrInvalidProductID        = errors.New("invalid product id")
	ErrInvalidUserID           = errors.New("invalid user id")
	ErrProductNameRequired     = errors.New("product name is required")
	ErrProductAlreadyExists    = errors.New("product already exists")
	ErrProductNotFound         = errors.New("product not found")
	ErrProductNameNotChanged   = errors.New("product name has not changed")
	ErrProductAlreadyChanged   = errors.New("product already changed by other request")
	ErrProductAlreadyApproved  = errors.New("product already approved")
	ErrProductAlreadyRejected  = errors.New("product already rejected")
	ErrProductAlreadyDeleted   = errors.New("product already deleted")
	ErrProductNotDeleted       = errors.New("product not deleted")
	ErrInvalidProductPrice     = errors.New("invalid product price")
	ErrInvalidProductQuantity  = errors.New("invalid product quantity")
	ErrProductBlocked          = errors.New("product blocked")
	ErrProductNotBlocked       = errors.New("product not blocked")
)
