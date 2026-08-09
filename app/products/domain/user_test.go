package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestNewUser(t *testing.T) {
	t.Run("when_valid_uuid_then_created", func(t *testing.T) {
		t.Parallel()

		id := uuid.NewString()

		user, err := domain.NewUser(id)

		require.NoError(t, err)
		require.Equal(t, id, user.Value())
	})

	t.Run("when_invalid_uuid_then_error", func(t *testing.T) {
		t.Parallel()

		_, err := domain.NewUser("not-a-uuid")

		require.ErrorIs(t, err, domain.ErrInvalidUserID)
	})
}
