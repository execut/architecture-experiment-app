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

func TestServiceNormalizeName(t *testing.T) {
    t.Parallel()

    testCases := []struct {
        name     string
        input    string
        expected string
    }{
        {name: "when_no_spaces_then_unchanged", input: "Coffee", expected: "Coffee"},
        {name: "when_leading_trailing_spaces_then_trimmed", input: "  Coffee  ", expected: "Coffee"},
        {name: "when_multiple_internal_spaces_then_collapsed", input: "  Green   Tea  ", expected: "Green Tea"},
        {name: "when_only_spaces_then_empty", input: "   ", expected: ""},
    }

    for _, tc := range testCases {
        tc := tc
        t.Run(tc.name, func(t *testing.T) {
            t.Parallel()

            result := products.NormalizeName(tc.input)

            require.Equal(t, tc.expected, result)
        })
    }
}

func TestServiceStubMethods(t *testing.T) {    t.Parallel()

    svc := &products.Service{}
    ctx := context.Background()
    id := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    require.NoError(t, svc.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: id, UserID: userID, Price: 10}))
    require.NoError(t, svc.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: id, UserID: userID, Quantity: 5}))
    require.NoError(t, svc.DeleteProduct(ctx, contract.DeleteProduct{ProductID: id, UserID: userID}))
    require.NoError(t, svc.RestoreProduct(ctx, contract.RestoreProduct{ProductID: id, UserID: userID}))
    require.NoError(t, svc.BlockProduct(ctx, contract.BlockProduct{ProductID: id, ModeratorID: moderatorID}))
    require.NoError(t, svc.UnblockProduct(ctx, contract.UnblockProduct{ProductID: id, ModeratorID: moderatorID}))

    rejected, err := svc.RejectedProducts(ctx, contract.RejectedProducts{})
    require.NoError(t, err)
    require.Nil(t, rejected)

    listed, err := svc.ListProducts(ctx, contract.ListProducts{})
    require.NoError(t, err)
    require.Nil(t, listed)

    searched, err := svc.SearchProducts(ctx, contract.SearchProducts{})
    require.NoError(t, err)
    require.Nil(t, searched)

    stats, err := svc.ModerationStatistics(ctx, contract.ModerationStatistics{})
    require.NoError(t, err)
    require.Equal(t, contract.ModerationStats{}, stats)
}
