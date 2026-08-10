package products_test

import (
    "testing"

    "architecture-bricks/app/products"
    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    "github.com/stretchr/testify/require"
)

func TestErrorMapper(t *testing.T) {
    t.Parallel()

    mapper := products.NewErrorMapper()

    testCases := []struct {
        name     string
        err      error
        expected error
    }{
        {name: "invalid_product_id", err: domain.ErrInvalidProductID, expected: contract.ErrInvalidProductID},
        {name: "invalid_user_id", err: domain.ErrInvalidUserID, expected: contract.ErrInvalidUserID},
        {name: "product_name_required", err: domain.ErrProductNameRequired, expected: contract.ErrProductNameRequired},
        {name: "product_name_not_changed", err: domain.ErrProductNameNotChanged, expected: contract.ErrProductNameNotChanged},
        {name: "product_already_approved", err: domain.ErrProductAlreadyApproved, expected: contract.ErrProductAlreadyApproved},
        {name: "product_already_rejected", err: domain.ErrProductAlreadyRejected, expected: contract.ErrProductAlreadyRejected},
        {name: "product_already_deleted", err: domain.ErrProductAlreadyDeleted, expected: contract.ErrProductAlreadyDeleted},
        {name: "product_price_required", err: domain.ErrProductPriceRequired, expected: contract.ErrProductPriceRequired},
        {name: "product_quantity_required", err: domain.ErrProductQuantityRequired, expected: contract.ErrProductQuantityRequired},
        {name: "product_name_too_long", err: domain.ErrProductNameTooLong, expected: contract.ErrProductNameTooLong},
        {name: "product_price_exceeded", err: domain.ErrProductPriceExceeded, expected: contract.ErrProductPriceExceeded},
        {name: "self_moderation", err: domain.ErrSelfModeration, expected: contract.ErrSelfModeration},
        {name: "reject_reason_too_short", err: domain.ErrRejectReasonTooShort, expected: contract.ErrRejectReasonTooShort},
        {name: "second_reject_reason_too_short", err: domain.ErrSecondRejectReasonTooShort, expected: contract.ErrSecondRejectReasonTooShort},
        {name: "product_blocked", err: domain.ErrProductBlocked, expected: contract.ErrProductBlocked},
        {name: "product_cannot_be_approved", err: domain.ErrProductCannotBeApproved, expected: contract.ErrProductCannotBeApproved},
        {name: "unknown_error_passthrough", err: contract.ErrProductAlreadyExists, expected: contract.ErrProductAlreadyExists},
    }

    for _, tc := range testCases {
        tc := tc

        t.Run(tc.name, func(t *testing.T) {
            t.Parallel()

            mapped := mapper.Map(tc.err)

            require.ErrorIs(t, mapped, tc.expected)
        })
    }
}
