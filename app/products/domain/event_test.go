package domain_test

import (
    "encoding/json"
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/stretchr/testify/require"
)

func TestEventFromStored(t *testing.T) {
    t.Parallel()

    t.Run("when_created_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductCreated{UserID: "user", Name: "Coffee", Category: "Bev", Description: "desc", Price: 100, Quantity: 5, LowStockThreshold: 10})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductCreated, 1, payload)

        require.NoError(t, err)
        require.Equal(t, int64(1), event.Version())
        created, ok := event.Payload().(domain.EventProductCreated)
        require.True(t, ok)
        require.Equal(t, "user", created.UserID)
        require.Equal(t, "Coffee", created.Name)
        require.Equal(t, "Bev", created.Category)
        require.Equal(t, "desc", created.Description)
        require.Equal(t, uint64(100), created.Price)
        require.Equal(t, uint64(5), created.Quantity)
        require.Equal(t, uint64(10), created.LowStockThreshold)
    })

    t.Run("when_updated_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductUpdated{Name: "Tea"})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductUpdated, 2, payload)

        require.NoError(t, err)
        updated, ok := event.Payload().(domain.EventProductUpdated)
        require.True(t, ok)
        require.Equal(t, "Tea", updated.Name)
    })

    t.Run("when_approved_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductApproved{ModeratorID: "mod", Name: "Tea", Reason: "ok"})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductApproved, 3, payload)

        require.NoError(t, err)
        approved, ok := event.Payload().(domain.EventProductApproved)
        require.True(t, ok)
        require.Equal(t, "mod", approved.ModeratorID)
        require.Equal(t, "Tea", approved.Name)
        require.Equal(t, "ok", approved.Reason)
    })

    t.Run("when_rejected_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductRejected{ModeratorID: "mod", Name: "Tea", Reason: "bad"})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductRejected, 4, payload)

        require.NoError(t, err)
        rejected, ok := event.Payload().(domain.EventProductRejected)
        require.True(t, ok)
        require.Equal(t, "mod", rejected.ModeratorID)
        require.Equal(t, "Tea", rejected.Name)
        require.Equal(t, "bad", rejected.Reason)
    })

    t.Run("when_auto_approved_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductAutoApproved{Name: "Кот"})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductAutoApproved, 5, payload)

        require.NoError(t, err)
        autoApproved, ok := event.Payload().(domain.EventProductAutoApproved)
        require.True(t, ok)
        require.Equal(t, "Кот", autoApproved.Name)
    })

    t.Run("when_deleted_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductDeleted{UserID: "user", Reason: "no longer needed"})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductDeleted, 6, payload)

        require.NoError(t, err)
        deleted, ok := event.Payload().(domain.EventProductDeleted)
        require.True(t, ok)
        require.Equal(t, "user", deleted.UserID)
        require.Equal(t, "no longer needed", deleted.Reason)
    })

    t.Run("when_restored_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductRestored{UserID: "user"})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductRestored, 7, payload)

        require.NoError(t, err)
        restored, ok := event.Payload().(domain.EventProductRestored)
        require.True(t, ok)
        require.Equal(t, "user", restored.UserID)
    })

    t.Run("when_price_changed_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductPriceChanged{Price: 2500, RequiresModeration: true})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductPriceChanged, 8, payload)

        require.NoError(t, err)
        priceChanged, ok := event.Payload().(domain.EventProductPriceChanged)
        require.True(t, ok)
        require.Equal(t, uint64(2500), priceChanged.Price)
        require.True(t, priceChanged.RequiresModeration)
    })

    t.Run("when_quantity_changed_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductQuantityChanged{Quantity: 50})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductQuantityChanged, 9, payload)

        require.NoError(t, err)
        quantityChanged, ok := event.Payload().(domain.EventProductQuantityChanged)
        require.True(t, ok)
        require.Equal(t, uint64(50), quantityChanged.Quantity)
    })

    t.Run("when_blocked_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductBlocked{ModeratorID: "mod", Reason: "bad"})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductBlocked, 10, payload)

        require.NoError(t, err)
        blocked, ok := event.Payload().(domain.EventProductBlocked)
        require.True(t, ok)
        require.Equal(t, "mod", blocked.ModeratorID)
        require.Equal(t, "bad", blocked.Reason)
    })

    t.Run("when_unblocked_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductUnblocked{ModeratorID: "mod"})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductUnblocked, 11, payload)

        require.NoError(t, err)
        unblocked, ok := event.Payload().(domain.EventProductUnblocked)
        require.True(t, ok)
        require.Equal(t, "mod", unblocked.ModeratorID)
    })

    t.Run("when_category_changed_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductCategoryChanged{Category: "Food"})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductCategoryChanged, 12, payload)

        require.NoError(t, err)
        catChanged, ok := event.Payload().(domain.EventProductCategoryChanged)
        require.True(t, ok)
        require.Equal(t, "Food", catChanged.Category)
    })

    t.Run("when_description_changed_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductDescriptionChanged{Description: "desc"})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductDescriptionChanged, 13, payload)

        require.NoError(t, err)
        descChanged, ok := event.Payload().(domain.EventProductDescriptionChanged)
        require.True(t, ok)
        require.Equal(t, "desc", descChanged.Description)
    })

    t.Run("when_auto_rejected_event_then_reconstructed", func(t *testing.T) {
        t.Parallel()

        payload, err := json.Marshal(domain.EventProductAutoRejected{Description: "desc"})
        require.NoError(t, err)

        event, err := domain.EventFromStored(domain.EventTypeProductAutoRejected, 14, payload)

        require.NoError(t, err)
        autoRejected, ok := event.Payload().(domain.EventProductAutoRejected)
        require.True(t, ok)
        require.Equal(t, "desc", autoRejected.Description)
    })

    t.Run("when_unknown_event_type_then_error", func(t *testing.T) {
        t.Parallel()

        _, err := domain.EventFromStored("unknown", 1, []byte("{}"))

        require.Error(t, err)
    })
}
