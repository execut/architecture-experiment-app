package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/stretchr/testify/require"
)

func TestValidateRejectReason(t *testing.T) {
    t.Parallel()

    t.Run("when_empty_then_error", func(t *testing.T) {
        t.Parallel()

        err := domain.ValidateRejectReason("")

        require.ErrorIs(t, err, domain.ErrRejectReasonRequired)
    })

    t.Run("when_too_short_then_error", func(t *testing.T) {
        t.Parallel()

        err := domain.ValidateRejectReason("Short")

        require.ErrorIs(t, err, domain.ErrRejectReasonTooShort)
    })

    t.Run("when_valid_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := domain.ValidateRejectReason("Wrong category")

        require.NoError(t, err)
    })
}

func TestValidateSecondRejectReason(t *testing.T) {
    t.Parallel()

    t.Run("when_too_short_then_error", func(t *testing.T) {
        t.Parallel()

        err := domain.ValidateSecondRejectReason("Второе отклонение коротко")

        require.ErrorIs(t, err, domain.ErrSecondRejectReasonTooShort)
    })

    t.Run("when_long_enough_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := domain.ValidateSecondRejectReason("Причина отклонения должна содержать не менее пятидесяти символов.")

        require.NoError(t, err)
    })

    t.Run("when_empty_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := domain.ValidateSecondRejectReason("")

        require.NoError(t, err)
    })
}
