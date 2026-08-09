package products_test

import (
    "context"
    "testing"

    "architecture-bricks/app/products"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestServiceCreateProductValidation(t *testing.T) {
    t.Parallel()

    svc := &products.Service{}
    ctx := context.Background()
    validID := uuid.NewString()

    t.Run("when_invalid_product_id_then_ErrInvalidProductID", func(t *testing.T) {
        t.Parallel()

        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: "not-a-uuid",
            UserID:    validID,
            Name:      "Coffee",
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_invalid_user_id_then_ErrInvalidUserID", func(t *testing.T) {
        t.Parallel()

        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: validID,
            UserID:    "not-a-uuid",
            Name:      "Coffee",
        })

        require.ErrorIs(t, err, contract.ErrInvalidUserID)
    })

    t.Run("when_empty_name_then_ErrProductNameRequired", func(t *testing.T) {
        t.Parallel()

        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: validID,
            UserID:    validID,
            Name:      "",
        })

        require.ErrorIs(t, err, contract.ErrProductNameRequired)
    })
}

func TestServiceStubMethods(t *testing.T) {
    t.Parallel()

    svc := &products.Service{}
    ctx := context.Background()
    id := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    require.NoError(t, svc.UpdateProduct(ctx, contract.UpdateProduct{ProductID: id, UserID: userID, Name: "Tea"}))
    require.NoError(t, svc.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: id, UserID: userID, Price: 10}))
    require.NoError(t, svc.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: id, UserID: userID, Quantity: 5}))
    require.NoError(t, svc.ApproveProduct(ctx, contract.ApproveProduct{ProductID: id, ModeratorID: moderatorID}))
    require.NoError(t, svc.RejectProduct(ctx, contract.RejectProduct{ProductID: id, ModeratorID: moderatorID}))
    require.NoError(t, svc.DeleteProduct(ctx, contract.DeleteProduct{ProductID: id, UserID: userID}))
    require.NoError(t, svc.RestoreProduct(ctx, contract.RestoreProduct{ProductID: id, UserID: userID}))
    require.NoError(t, svc.BlockProduct(ctx, contract.BlockProduct{ProductID: id, ModeratorID: moderatorID}))
    require.NoError(t, svc.UnblockProduct(ctx, contract.UnblockProduct{ProductID: id, ModeratorID: moderatorID}))

    product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: id})
    require.NoError(t, err)
    require.Equal(t, contract.Product{}, product)

    pending, err := svc.PendingProducts(ctx, contract.PendingProducts{})
    require.NoError(t, err)
    require.Nil(t, pending)

    rejected, err := svc.RejectedProducts(ctx, contract.RejectedProducts{})
    require.NoError(t, err)
    require.Nil(t, rejected)

    listed, err := svc.ListProducts(ctx, contract.ListProducts{})
    require.NoError(t, err)
    require.Nil(t, listed)

    searched, err := svc.SearchProducts(ctx, contract.SearchProducts{})
    require.NoError(t, err)
    require.Nil(t, searched)

    history, err := svc.ProductHistory(ctx, contract.ProductHistory{ProductID: id})
    require.NoError(t, err)
    require.Nil(t, history)

    stats, err := svc.ModerationStatistics(ctx, contract.ModerationStatistics{})
    require.NoError(t, err)
    require.Equal(t, contract.ModerationStats{}, stats)
}
