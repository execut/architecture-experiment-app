package domain_test

import (
	"encoding/json"
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUserID(t *testing.T) {
	t.Parallel()

	t.Run("when_valid_uuid_then_created", func(t *testing.T) {
		t.Parallel()

		value := uuid.NewString()

		userID, err := domain.NewUserID(value)

		require.NoError(t, err)
		require.Equal(t, value, userID.String())
	})

	t.Run("when_invalid_uuid_then_error", func(t *testing.T) {
		t.Parallel()

		_, err := domain.NewUserID("not-a-uuid")

		require.ErrorIs(t, err, domain.ErrInvalidUserID)
	})

	t.Run("when_marshal_then_json_string", func(t *testing.T) {
		t.Parallel()

		value := uuid.NewString()
		userID, err := domain.NewUserID(value)
		require.NoError(t, err)

		data, err := json.Marshal(userID)

		require.NoError(t, err)
		require.Equal(t, `"`+value+`"`, string(data))
	})

	t.Run("when_unmarshal_then_user_id", func(t *testing.T) {
		t.Parallel()

		value := uuid.NewString()

		var userID domain.UserID

		err := json.Unmarshal([]byte(`"`+value+`"`), &userID)

		require.NoError(t, err)
		require.Equal(t, value, userID.String())
	})
}
