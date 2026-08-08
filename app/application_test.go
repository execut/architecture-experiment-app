package app_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"architecture-bricks/app"
)

func TestNewApplication(t *testing.T) {
	t.Parallel()

	app.DatabaseURL = "postgres://postgres@localhost:15433/products?sslmode=disable"

	application, err := app.NewApplication(context.Background())

	require.NoError(t, err)
	require.NotNil(t, application)
}
