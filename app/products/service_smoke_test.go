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

// Тесты-заглушки для ещё не реализованных (stub) методов контракта.
func TestStubMethods(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)
    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    ctx := context.Background()
    id := uuid.NewString()
    userID := uuid.NewString()

    require.NoError(t, service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: id, UserID: userID, Name: testProductName}))
    require.NoError(t, service.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: id, UserID: userID}))
    require.NoError(t, service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: id, UserID: userID}))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: id}))
    require.NoError(t, service.RejectProduct(ctx, contract.RejectProduct{ProductID: id}))
    require.NoError(t, service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: id, UserID: userID}))
    require.NoError(t, service.RestoreProduct(ctx, contract.RestoreProduct{ProductID: id, UserID: userID}))
    require.NoError(t, service.BlockProduct(ctx, contract.BlockProduct{ProductID: id}))
    require.NoError(t, service.UnblockProduct(ctx, contract.UnblockProduct{ProductID: id}))

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: id})
    require.NoError(t, err)
    require.Equal(t, contract.Product{}, product)

    pending, err := service.PendingProducts(ctx, contract.PendingProducts{})
    require.NoError(t, err)
    require.Empty(t, pending)

    rejected, err := service.RejectedProducts(ctx, contract.RejectedProducts{})
    require.NoError(t, err)
    require.Empty(t, rejected)

    list, err := service.ListProducts(ctx, contract.ListProducts{})
    require.NoError(t, err)
    require.Empty(t, list)

    search, err := service.SearchProducts(ctx, contract.SearchProducts{})
    require.NoError(t, err)
    require.Empty(t, search)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: id})
    require.NoError(t, err)
    require.Empty(t, history)

    stats, err := service.ModerationStatistics(ctx, contract.ModerationStatistics{})
    require.NoError(t, err)
    require.Equal(t, contract.ModerationStats{}, stats)
}
