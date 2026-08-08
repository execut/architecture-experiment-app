package domain_test

import (
	"encoding/json"
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func TestStatus(t *testing.T) {
	t.Parallel()

	t.Run("when_pending_then_string", func(t *testing.T) {
		t.Parallel()

		require.Equal(t, "pending", domain.StatusPending.String())
	})

	t.Run("when_marshal_then_json_string", func(t *testing.T) {
		t.Parallel()

		data, err := json.Marshal(domain.StatusPending)

		require.NoError(t, err)
		require.Equal(t, `"pending"`, string(data))
	})

	t.Run("when_unmarshal_then_status", func(t *testing.T) {
		t.Parallel()

		var status domain.Status

		err := json.Unmarshal([]byte(`"pending"`), &status)

		require.NoError(t, err)
		require.Equal(t, domain.StatusPending, status)
	})
}
