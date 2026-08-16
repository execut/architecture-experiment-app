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

    t.Run("when_invalid_product_id_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrInvalidProductID)

        require.ErrorIs(t, mapped, contract.ErrInvalidProductID)
    })

    t.Run("when_invalid_user_id_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrInvalidUserID)

        require.ErrorIs(t, mapped, contract.ErrInvalidUserID)
    })

    t.Run("when_product_name_required_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductNameRequired)

        require.ErrorIs(t, mapped, contract.ErrProductNameRequired)
    })

    t.Run("when_product_already_exists_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductAlreadyExists)

        require.ErrorIs(t, mapped, contract.ErrProductAlreadyExists)
    })

    t.Run("when_product_not_found_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductNotFound)

        require.ErrorIs(t, mapped, contract.ErrProductNotFound)
    })

    t.Run("when_product_name_not_changed_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductNameNotChanged)

        require.ErrorIs(t, mapped, contract.ErrProductNameNotChanged)
    })

    t.Run("when_product_already_changed_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductAlreadyChanged)

        require.ErrorIs(t, mapped, contract.ErrProductAlreadyChanged)
    })

    t.Run("when_product_already_approved_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductAlreadyApproved)

        require.ErrorIs(t, mapped, contract.ErrProductAlreadyApproved)
    })

    t.Run("when_product_already_rejected_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductAlreadyRejected)

        require.ErrorIs(t, mapped, contract.ErrProductAlreadyRejected)
    })

    t.Run("when_product_already_deleted_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductAlreadyDeleted)

        require.ErrorIs(t, mapped, contract.ErrProductAlreadyDeleted)
    })

    t.Run("when_product_price_required_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductPriceRequired)

        require.ErrorIs(t, mapped, contract.ErrProductPriceRequired)
    })

    t.Run("when_product_quantity_required_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductQuantityRequired)

        require.ErrorIs(t, mapped, contract.ErrProductQuantityRequired)
    })

    t.Run("when_product_name_too_long_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductNameTooLong)

        require.ErrorIs(t, mapped, contract.ErrProductNameTooLong)
    })

    t.Run("when_product_price_exceeded_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductPriceExceeded)

        require.ErrorIs(t, mapped, contract.ErrProductPriceExceeded)
    })

    t.Run("when_self_moderation_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrSelfModeration)

        require.ErrorIs(t, mapped, contract.ErrSelfModeration)
    })

    t.Run("when_reject_reason_too_short_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrRejectReasonTooShort)

        require.ErrorIs(t, mapped, contract.ErrRejectReasonTooShort)
    })

    t.Run("when_product_blocked_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductBlocked)

        require.ErrorIs(t, mapped, contract.ErrProductBlocked)
    })

    t.Run("when_second_reject_reason_too_short_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrSecondRejectReasonTooShort)

        require.ErrorIs(t, mapped, contract.ErrSecondRejectReasonTooShort)
    })

    t.Run("when_product_cannot_be_approved_then_mapped", func(t *testing.T) {
        t.Parallel()

        mapped := mapper.Map(domain.ErrProductCannotBeApproved)

        require.ErrorIs(t, mapped, contract.ErrProductCannotBeApproved)
    })

    t.Run("when_unknown_error_then_returned_as_is", func(t *testing.T) {
        t.Parallel()

        original := errors.New("some error")

        mapped := mapper.Map(original)

        require.ErrorIs(t, mapped, original)
    })
}
