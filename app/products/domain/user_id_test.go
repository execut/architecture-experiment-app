package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestUserID(t *testing.T) {
    t.Parallel()

    t.Run("when_valid_uuid_then_created", func(t *testing.T) {
        t.Parallel()

        id := uuid.NewString()

        userID, err := domain.NewUserID(id)

        require.NoError(t, err)
        require.Equal(t, id, userID.String())
        require.Equal(t, uuid.MustParse(id), userID.Value())
    })

    t.Run("when_invalid_uuid_then_error", func(t *testing.T) {
        t.Parallel()

        _, err := domain.NewUserID("not-a-uuid")

        require.ErrorIs(t, err, domain.ErrInvalidUserID)
    })
}
