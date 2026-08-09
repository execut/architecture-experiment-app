package domain_test

import (
	"encoding/json"
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func TestQuantity(t *testing.T) {
	t.Parallel()

	t.Run("when_value_then_returned", func(t *testing.T) {
		t.Parallel()

		quantity := domain.NewQuantity(100)

		require.Equal(t, uint64(100), quantity.Value())
	})

	t.Run("when_marshal_then_json_number", func(t *testing.T) {
		t.Parallel()

		data, err := json.Marshal(domain.NewQuantity(100))

		require.NoError(t, err)
		require.Equal(t, "100", string(data))
	})

	t.Run("when_unmarshal_then_quantity", func(t *testing.T) {
		t.Parallel()

		var quantity domain.Quantity

		err := json.Unmarshal([]byte("100"), &quantity)

		require.NoError(t, err)
		require.Equal(t, uint64(100), quantity.Value())
	})
}
