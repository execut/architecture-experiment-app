package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
	t.Parallel()

	var product *domain.Product
	var id domain.ProductID

	t.Run("when_create_product_then_created", func(t *testing.T) {
		var err error

		id, err = domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product = domain.NewProduct(id)
		product.Create(name, userID)

		require.Equal(t, id.String(), product.ID().String())
		require.Equal(t, name.String(), product.Name().String())
		require.Equal(t, userID.String(), product.UserID().String())
		require.Equal(t, domain.StatusPending, product.Status())
		require.Equal(t, 1, product.Version().Value())
		require.Len(t, product.EventList(), 1)
	})

	t.Run("when_clean_event_list_then_empty", func(t *testing.T) {
		require.Len(t, product.EventList(), 1)

		product.CleanEventList()

		require.Empty(t, product.EventList())
	})
}
