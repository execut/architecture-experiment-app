package products_test

import (
    "testing"

    "architecture-bricks/app/products"
    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"

    events "architecture-bricks/pkg/optimistic-locking/business-events/domain"

    "github.com/stretchr/testify/require"
)

func TestMapEventToHistoryRow(t *testing.T) {
    t.Parallel()

    t.Run("when_created_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(1, domain.EventProductCreated{UserID: "user", Name: "Coffee"})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.EventProductCreated, row.Event)
        require.Equal(t, "Coffee", row.Name)
    })

    t.Run("when_updated_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(2, domain.EventProductUpdated{Name: "Tea"})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.EventProductUpdated, row.Event)
        require.Equal(t, "Tea", row.Name)
    })

    t.Run("when_approved_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(3, domain.EventProductApproved{ModeratorID: "mod", Name: "Tea"})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.EventProductApproved, row.Event)
        require.Equal(t, "mod", row.ModeratorID)
        require.Equal(t, "Tea", row.Name)
        require.Equal(t, contract.ProductApproveReasonModerator, row.ApproveReason)
    })

    t.Run("when_rejected_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(4, domain.EventProductRejected{ModeratorID: "mod", Name: "Tea"})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.EventProductRejected, row.Event)
        require.Equal(t, "Tea", row.Name)
        require.Equal(t, contract.ProductRejectionReasonModerator, row.RejectionReason)
    })

    t.Run("when_auto_approved_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(5, domain.EventProductAutoApproved{Name: "Кот"})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.EventProductAutoApproved, row.Event)
        require.Equal(t, "Кот", row.Name)
        require.Equal(t, contract.ProductApproveReasonAuto, row.ApproveReason)
    })

    t.Run("when_deleted_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(6, domain.EventProductDeleted{UserID: "user", Reason: "no longer needed"})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.EventProductDeleted, row.Event)
        require.Equal(t, "no longer needed", row.Reason)
    })

    t.Run("when_restored_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(7, domain.EventProductRestored{UserID: "user"})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.EventProductRestored, row.Event)
    })

    t.Run("when_price_changed_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(8, domain.EventProductPriceChanged{Price: 2500})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.EventProductPriceChanged, row.Event)
        require.Equal(t, uint64(2500), row.Price)
    })

    t.Run("when_quantity_changed_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(9, domain.EventProductQuantityChanged{Quantity: 50})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.EventProductQuantityChanged, row.Event)
        require.Equal(t, uint64(50), row.Quantity)
    })

    t.Run("when_blocked_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(10, domain.EventProductBlocked{ModeratorID: "mod", Reason: "bad"})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.EventProductBlocked, row.Event)
        require.Equal(t, "mod", row.ModeratorID)
        require.Equal(t, "bad", row.Reason)
    })

    t.Run("when_unblocked_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(11, domain.EventProductUnblocked{ModeratorID: "mod"})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.EventProductUnblocked, row.Event)
        require.Equal(t, "mod", row.ModeratorID)
    })

    t.Run("when_category_changed_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(12, domain.EventProductCategoryChanged{Category: "Food"})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.ProductEvent(domain.EventTypeProductCategoryChanged), row.Event)
        require.Equal(t, "Food", row.Category)
    })

    t.Run("when_description_changed_event_then_row", func(t *testing.T) {
        t.Parallel()

        event := events.NewEvent(13, domain.EventProductDescriptionChanged{Description: "desc"})

        row := products.MapEventToHistoryRow(event)

        require.Equal(t, contract.ProductEvent(domain.EventTypeProductDescriptionChanged), row.Event)
    })
}
