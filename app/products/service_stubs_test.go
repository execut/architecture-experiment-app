package products

import (
    "context"
    "testing"

    "architecture-bricks/contract"

    "github.com/stretchr/testify/require"
)

// TestService_StubMethods покрывает заглушки контракта, которые обязаны
// существовать для компиляции contract.Application, но ещё не реализованы.
func TestService_StubMethods(t *testing.T) {
    t.Parallel()

    s := &Service{}
    ctx := context.Background()

    t.Run("when_update_product_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := s.UpdateProduct(ctx, contract.UpdateProduct{})

        require.NoError(t, err)
    })

    t.Run("when_update_product_price_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := s.UpdateProductPrice(ctx, contract.UpdateProductPrice{})

        require.NoError(t, err)
    })

    t.Run("when_update_product_quantity_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := s.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{})

        require.NoError(t, err)
    })

    t.Run("when_approve_product_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := s.ApproveProduct(ctx, contract.ApproveProduct{})

        require.NoError(t, err)
    })

    t.Run("when_reject_product_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := s.RejectProduct(ctx, contract.RejectProduct{})

        require.NoError(t, err)
    })

    t.Run("when_delete_product_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := s.DeleteProduct(ctx, contract.DeleteProduct{})

        require.NoError(t, err)
    })

    t.Run("when_restore_product_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := s.RestoreProduct(ctx, contract.RestoreProduct{})

        require.NoError(t, err)
    })

    t.Run("when_block_product_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := s.BlockProduct(ctx, contract.BlockProduct{})

        require.NoError(t, err)
    })

    t.Run("when_unblock_product_then_no_error", func(t *testing.T) {
        t.Parallel()

        err := s.UnblockProduct(ctx, contract.UnblockProduct{})

        require.NoError(t, err)
    })

    t.Run("when_get_product_then_zero_value_and_no_error", func(t *testing.T) {
        t.Parallel()

        product, err := s.GetProduct(ctx, contract.GetProduct{})

        require.NoError(t, err)
        require.Equal(t, contract.Product{}, product)
    })

    t.Run("when_pending_products_then_no_error", func(t *testing.T) {
        t.Parallel()

        products, err := s.PendingProducts(ctx, contract.PendingProducts{})

        require.NoError(t, err)
        require.Nil(t, products)
    })

    t.Run("when_rejected_products_then_no_error", func(t *testing.T) {
        t.Parallel()

        products, err := s.RejectedProducts(ctx, contract.RejectedProducts{})

        require.NoError(t, err)
        require.Nil(t, products)
    })

    t.Run("when_list_products_then_no_error", func(t *testing.T) {
        t.Parallel()

        products, err := s.ListProducts(ctx, contract.ListProducts{})

        require.NoError(t, err)
        require.Nil(t, products)
    })

    t.Run("when_search_products_then_no_error", func(t *testing.T) {
        t.Parallel()

        products, err := s.SearchProducts(ctx, contract.SearchProducts{})

        require.NoError(t, err)
        require.Nil(t, products)
    })

    t.Run("when_product_history_then_no_error", func(t *testing.T) {
        t.Parallel()

        history, err := s.ProductHistory(ctx, contract.ProductHistory{})

        require.NoError(t, err)
        require.Nil(t, history)
    })

    t.Run("when_moderation_statistics_then_zero_value_and_no_error", func(t *testing.T) {
        t.Parallel()

        stats, err := s.ModerationStatistics(ctx, contract.ModerationStatistics{})

        require.NoError(t, err)
        require.Equal(t, contract.ModerationStats{}, stats)
    })
}
