package products_test

import (
    "errors"
    "testing"

    "architecture-bricks/app/products"
    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    "github.com/stretchr/testify/require"
)

func TestMapper(t *testing.T) {
    t.Parallel()

    mapper := products.Mapper{}

    t.Run("when_invalid_product_id_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrInvalidProductID)

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_invalid_user_id_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrInvalidUserID)

        require.ErrorIs(t, err, contract.ErrInvalidUserID)
    })

    t.Run("when_product_name_required_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductNameRequired)

        require.ErrorIs(t, err, contract.ErrProductNameRequired)
    })

    t.Run("when_product_already_exists_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductAlreadyExists)

        require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
    })

    t.Run("when_product_not_found_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductNotFound)

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_product_name_not_changed_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductNameNotChanged)

        require.ErrorIs(t, err, contract.ErrProductNameNotChanged)
    })

    t.Run("when_product_already_changed_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductAlreadyChanged)

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })

    t.Run("when_product_already_approved_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductAlreadyApproved)

        require.ErrorIs(t, err, contract.ErrProductAlreadyApproved)
    })

    t.Run("when_product_already_rejected_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductAlreadyRejected)

        require.ErrorIs(t, err, contract.ErrProductAlreadyRejected)
    })

    t.Run("when_product_already_deleted_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductAlreadyDeleted)

        require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
    })

    t.Run("when_product_not_deleted_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductNotDeleted)

        require.ErrorIs(t, err, contract.ErrProductNotDeleted)
    })

    t.Run("when_product_price_required_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductPriceRequired)

        require.ErrorIs(t, err, contract.ErrProductPriceRequired)
    })

    t.Run("when_product_quantity_required_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductQuantityRequired)

        require.ErrorIs(t, err, contract.ErrProductQuantityRequired)
    })

    t.Run("when_product_name_too_long_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductNameTooLong)

        require.ErrorIs(t, err, contract.ErrProductNameTooLong)
    })

    t.Run("when_product_name_invalid_chars_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductNameInvalidChars)

        require.ErrorIs(t, err, contract.ErrProductNameInvalidChars)
    })

    t.Run("when_product_price_exceeded_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductPriceExceeded)

        require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
    })

    t.Run("when_self_moderation_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrSelfModeration)

        require.ErrorIs(t, err, contract.ErrSelfModeration)
    })

    t.Run("when_reject_reason_required_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrRejectReasonRequired)

        require.ErrorIs(t, err, contract.ErrRejectReasonRequired)
    })

    t.Run("when_reject_reason_too_short_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrRejectReasonTooShort)

        require.ErrorIs(t, err, contract.ErrRejectReasonTooShort)
    })

    t.Run("when_second_reject_reason_too_short_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrSecondRejectReasonTooShort)

        require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
    })

    t.Run("when_product_blocked_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductBlocked)

        require.ErrorIs(t, err, contract.ErrProductBlocked)
    })

    t.Run("when_product_cannot_be_approved_then_contract_error", func(t *testing.T) {
        t.Parallel()

        err := mapper.Map(domain.ErrProductCannotBeApproved)

        require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
    })

    t.Run("when_unknown_error_then_same_error", func(t *testing.T) {
        t.Parallel()

        unknownErr := errors.New("unknown")

        err := mapper.Map(unknownErr)

        require.ErrorIs(t, err, unknownErr)
    })
}
