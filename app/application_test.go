package app_test

import (
    "context"
    "testing"

    "architecture-bricks/app"

    "github.com/stretchr/testify/require"
)

func TestNewApplication(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    application, err := app.NewApplication(ctx)

    require.NoError(t, err)
    require.NotNil(t, application)
}
