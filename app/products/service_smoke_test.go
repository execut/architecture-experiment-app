package products_test

import (
    "context"
    "testing"

    "architecture-bricks/app/products"
    "architecture-bricks/app/products/tests_common/mocks"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
    "go.uber.org/mock/gomock"
)

func newSmokeService(t *testing.T) *products.Service {
    t.Helper()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    return service
}

func TestServiceSmoke_StubMethods(t *testing.T) {
    t.Parallel()

    service := newSmokeService(t)
    ctx := context.Background()
    id := uuid.NewString()

    require.NoError(t, service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: id, Name: "Tea"}))
    require.NoError(t, service.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: id, Price: 10}))
    require.NoError(t, service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: id, Quantity: 5}))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: id}))
    require.NoError(t, service.RejectProduct(ctx, contract.RejectProduct{ProductID: id}))
    require.NoError(t, service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: id}))
    require.NoError(t, service.RestoreProduct(ctx, contract.RestoreProduct{ProductID: id}))
    require.NoError(t, service.BlockProduct(ctx, contract.BlockProduct{ProductID: id}))
    require.NoError(t, service.UnblockProduct(ctx, contract.UnblockProduct{ProductID: id}))
}

func TestServiceSmoke_ReadMethods(t *testing.T) {
    t.Parallel()

    service := newSmokeService(t)
    ctx := context.Background()
    id := uuid.NewString()

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: id})
    require.NoError(t, err)
    require.Zero(t, product)

    productsList, err := service.PendingProducts(ctx, contract.PendingProducts{})
    require.NoError(t, err)
    require.Empty(t, productsList)

    productsList, err = service.RejectedProducts(ctx, contract.RejectedProducts{})
    require.NoError(t, err)
    require.Empty(t, productsList)

    productsList, err = service.ListProducts(ctx, contract.ListProducts{})
    require.NoError(t, err)
    require.Empty(t, productsList)

    productsList, err = service.SearchProducts(ctx, contract.SearchProducts{})
    require.NoError(t, err)
    require.Empty(t, productsList)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: id})
    require.NoError(t, err)
    require.Empty(t, history)

    stats, err := service.ModerationStatistics(ctx, contract.ModerationStatistics{})
    require.NoError(t, err)
    require.Zero(t, stats)
}
