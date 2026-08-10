package app_test

import (
    "context"
    "testing"

    "architecture-bricks/app"

    "github.com/stretchr/testify/require"
)

func TestNewApplication(t *testing.T) {
    ctx := context.Background()

    application, err := app.NewApplication(ctx)

    require.NoError(t, err)
    require.NotNil(t, application)

    if closer, ok := application.(interface{ Close() }); ok {
        t.Cleanup(closer.Close)
    }
}
