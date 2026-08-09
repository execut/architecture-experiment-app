package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestNewModerator(t *testing.T) {
	t.Run("when_valid_uuid_then_created", func(t *testing.T) {
		t.Parallel()

		id := uuid.NewString()

		moderator, err := domain.NewModerator(id)

		require.NoError(t, err)
		require.Equal(t, id, moderator.Value())
	})

	t.Run("when_invalid_uuid_then_error", func(t *testing.T) {
		t.Parallel()

		_, err := domain.NewModerator("not-a-uuid")

		require.ErrorIs(t, err, domain.ErrInvalidUserID)
	})
}
