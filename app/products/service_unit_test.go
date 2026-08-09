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

    t.Run("when_require_price_quantity_and_zero_price_then_ErrProductPriceRequired", func(t *testing.T) {
        t.Parallel()

        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID:            validID,
            UserID:               validID,
            Name:                 "NoPrice",
            RequirePriceQuantity: true,
            Price:                0,
            Quantity:             100,
        })

        require.ErrorIs(t, err, contract.ErrProductPriceRequired)
    })

    t.Run("when_require_price_quantity_and_zero_quantity_then_ErrProductQuantityRequired", func(t *testing.T) {
        t.Parallel()

        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID:            validID,
            UserID:               validID,
            Name:                 "NoQuantity",
            RequirePriceQuantity: true,
            Price:                100,
            Quantity:             0,
        })

        require.ErrorIs(t, err, contract.ErrProductQuantityRequired)
    })

    t.Run("when_name_too_long_then_ErrProductNameTooLong", func(t *testing.T) {
        t.Parallel()

        longName := "A" + string(make([]byte, 200))

        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: validID,
            UserID:    validID,
            Name:      longName,
        })

        require.ErrorIs(t, err, contract.ErrProductNameTooLong)
    })

    t.Run("when_create_price_exceeds_max_then_ErrProductPriceExceeded", func(t *testing.T) {
        t.Parallel()

        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: validID,
            UserID:    validID,
            Name:      "PriceCap",
            Price:     10000001,
        })

        require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
    })

    t.Run("when_update_price_exceeds_max_then_ErrProductPriceExceeded", func(t *testing.T) {
        t.Parallel()

        err := svc.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: validID,
            UserID:    validID,
            Price:     10000001,
        })

        require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
    })

    t.Run("when_reject_reason_too_short_then_ErrRejectReasonTooShort", func(t *testing.T) {
        t.Parallel()

        err := svc.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   validID,
            ModeratorID: validID,
            Reason:      "Short",
        })

        require.ErrorIs(t, err, contract.ErrRejectReasonTooShort)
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
