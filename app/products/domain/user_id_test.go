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

        id, err := domain.NewUserID(value)

        require.NoError(t, err)
        require.Equal(t, value, id.String())
    })

    t.Run("when_invalid_uuid_then_error", func(t *testing.T) {
        t.Parallel()

        _, err := domain.NewUserID("not-a-uuid")

        require.ErrorIs(t, err, domain.ErrInvalidUserID)
    })
}

func TestUserIDJSON(t *testing.T) {
    t.Parallel()

    value := uuid.NewString()

    id, err := domain.NewUserID(value)
    require.NoError(t, err)

    t.Run("marshal", func(t *testing.T) {
        t.Parallel()

        data, err := json.Marshal(id)

        require.NoError(t, err)
        require.Equal(t, `"`+value+`"`, string(data))
    })

    t.Run("unmarshal", func(t *testing.T) {
        t.Parallel()

        var decoded domain.UserID
        err := json.Unmarshal([]byte(`"`+value+`"`), &decoded)

        require.NoError(t, err)
        require.Equal(t, value, decoded.String())
    })
}
