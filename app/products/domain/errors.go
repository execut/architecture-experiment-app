package domain

import "errors"

var (
    ErrInvalidProductID     = errors.New("invalid product id")
    ErrInvalidUserID        = errors.New("invalid user id")
    ErrProductNameRequired  = errors.New("product name is required")
    ErrProductAlreadyExists = errors.New("product already exists")
    ErrProductNotFound      = errors.New("product not found")
    ErrProductNameNotChanged = errors.New("product name has not changed")
    ErrProductAlreadyChanged = errors.New("product already changed by other request")
    ErrProductAlreadyApproved = errors.New("product already approved")
    ErrProductAlreadyRejected = errors.New("product already rejected")
    ErrProductAlreadyDeleted  = errors.New("product already deleted")
    ErrProductNotDeleted      = errors.New("product not deleted")
    ErrProductPriceRequired   = errors.New("product price is required")
    ErrProductQuantityRequired = errors.New("product quantity is required")
    ErrProductNameTooLong      = errors.New("product name too long")
    ErrProductNameInvalidChars = errors.New("product name contains invalid characters")
    ErrProductPriceExceeded    = errors.New("product price exceeds maximum")
    ErrSelfModeration          = errors.New("cannot moderate own product")
    ErrRejectReasonRequired    = errors.New("reject reason is required")
    ErrRejectReasonTooShort    = errors.New("reject reason must be at least 10 characters")
    ErrSecondRejectReasonTooShort = errors.New("reject reason must be at least 50 characters for repeated rejection")
    ErrProductBlocked          = errors.New("product blocked")
    ErrProductCannotBeApproved = errors.New("product cannot be approved")
)
