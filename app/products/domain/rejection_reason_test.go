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
}
