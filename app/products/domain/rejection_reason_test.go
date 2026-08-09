package domain_test

import (
	"encoding/json"
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func TestRejectionReason(t *testing.T) {
	t.Parallel()

	t.Run("when_moderator_then_string", func(t *testing.T) {
		t.Parallel()

		require.Equal(t, "Moderator", domain.RejectionReasonModerator.String())
	})

	t.Run("when_marshal_then_json_string", func(t *testing.T) {
		t.Parallel()

		data, err := json.Marshal(domain.RejectionReasonModerator)

		require.NoError(t, err)
		require.Equal(t, `"Moderator"`, string(data))
	})

	t.Run("when_unmarshal_then_reason", func(t *testing.T) {
		t.Parallel()

		var reason domain.RejectionReason

		err := json.Unmarshal([]byte(`"Moderator"`), &reason)

		require.NoError(t, err)
		require.Equal(t, domain.RejectionReasonModerator, reason)
	})

	t.Run("when_empty_then_required", func(t *testing.T) {
		t.Parallel()

		err := domain.ValidateRejectionReason("")

		require.ErrorIs(t, err, domain.ErrRejectReasonRequired)
	})

	t.Run("when_too_short_then_error", func(t *testing.T) {
		t.Parallel()

		err := domain.ValidateRejectionReason("Short")

		require.ErrorIs(t, err, domain.ErrRejectReasonTooShort)
	})

	t.Run("when_valid_then_no_error", func(t *testing.T) {
		t.Parallel()

		err := domain.ValidateRejectionReason("sufficiently long")

		require.NoError(t, err)
	})

	t.Run("when_second_too_short_then_error", func(t *testing.T) {
		t.Parallel()

		err := domain.ValidateSecondRejectionReason("второе отклонение коротко")

		require.ErrorIs(t, err, domain.ErrSecondRejectReasonTooShort)
	})

	t.Run("when_second_valid_then_no_error", func(t *testing.T) {
		t.Parallel()

		err := domain.ValidateSecondRejectionReason("причина отклонения должна содержать не менее пятидесяти символов")

		require.NoError(t, err)
	})
}
