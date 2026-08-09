package domain_test

import (
	"encoding/json"
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func TestPrice(t *testing.T) {
	t.Parallel()

	t.Run("when_value_then_returned", func(t *testing.T) {
		t.Parallel()

		price := domain.NewPrice(1500)

		require.Equal(t, uint64(1500), price.Value())
	})

	t.Run("when_marshal_then_json_number", func(t *testing.T) {
		t.Parallel()

		data, err := json.Marshal(domain.NewPrice(1500))

		require.NoError(t, err)
		require.Equal(t, "1500", string(data))
	})

	t.Run("when_unmarshal_then_price", func(t *testing.T) {
		t.Parallel()

		var price domain.Price

		err := json.Unmarshal([]byte("1500"), &price)

		require.NoError(t, err)
		require.Equal(t, uint64(1500), price.Value())
	})

	t.Run("when_validate_within_max_then_no_error", func(t *testing.T) {
		t.Parallel()

		err := domain.ValidatePrice(domain.NewPrice(5_000_000))

		require.NoError(t, err)
	})

	t.Run("when_validate_above_max_then_error", func(t *testing.T) {
		t.Parallel()

		err := domain.ValidatePrice(domain.NewPrice(10_000_001))

		require.ErrorIs(t, err, domain.ErrProductPriceExceeded)
	})
}
