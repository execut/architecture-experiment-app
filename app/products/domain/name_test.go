package domain_test

import (
	"encoding/json"
	"strings"
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func TestName(t *testing.T) {
	t.Parallel()

	t.Run("when_non_empty_then_created", func(t *testing.T) {
		t.Parallel()

		name, err := domain.NewName("Coffee")

		require.NoError(t, err)
		require.Equal(t, "Coffee", name.String())
	})

	t.Run("when_empty_then_error", func(t *testing.T) {
		t.Parallel()

		_, err := domain.NewName("")

		require.ErrorIs(t, err, domain.ErrProductNameRequired)
	})

	t.Run("when_extra_spaces_then_normalized", func(t *testing.T) {
		t.Parallel()

		name, err := domain.NewName("  Green   Tea  ")

		require.NoError(t, err)
		require.Equal(t, "Green Tea", name.String())
	})

	t.Run("when_leading_trailing_spaces_then_trimmed", func(t *testing.T) {
		t.Parallel()

		name, err := domain.NewName("  Coffee  ")

		require.NoError(t, err)
		require.Equal(t, "Coffee", name.String())
	})

	t.Run("when_only_spaces_then_error", func(t *testing.T) {
		t.Parallel()

		_, err := domain.NewName("   ")

		require.ErrorIs(t, err, domain.ErrProductNameRequired)
	})

	t.Run("when_too_long_then_error", func(t *testing.T) {
		t.Parallel()

		_, err := domain.NewName("A" + strings.Repeat("x", 200))

		require.ErrorIs(t, err, domain.ErrProductNameTooLong)
	})

	t.Run("when_marshal_then_json_string", func(t *testing.T) {
		t.Parallel()

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		data, err := json.Marshal(name)

		require.NoError(t, err)
		require.Equal(t, `"Coffee"`, string(data))
	})

	t.Run("when_unmarshal_then_name", func(t *testing.T) {
		t.Parallel()

		var name domain.Name

		err := json.Unmarshal([]byte(`"Coffee"`), &name)

		require.NoError(t, err)
		require.Equal(t, "Coffee", name.String())
	})
}
