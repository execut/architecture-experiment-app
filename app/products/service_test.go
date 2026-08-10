package products_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"architecture-bricks/app"
	"architecture-bricks/app/products"
	"architecture-bricks/contract"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestServiceProductLifecycle(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	t.Run("create", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Coffee",
		})
		require.NoError(t, err)
	})

	t.Run("get", func(t *testing.T) {
		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.Product{
			ID:     productID,
			Name:   "Coffee",
			UserID: userID,
			Status: contract.ProductStatusPending,
		}, product)
	})

	t.Run("rename", func(t *testing.T) {
		err := application.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Tea",
		})
		require.NoError(t, err)

		updated, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, "Tea", updated.Name)
	})

	t.Run("approve", func(t *testing.T) {
		err := application.ApproveProduct(ctx, contract.ApproveProduct{
			ProductID:   productID,
			ModeratorID: uuid.NewString(),
		})
		require.NoError(t, err)

		approved, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusApproved, approved.Status)
		require.Equal(t, contract.ProductApproveReasonModerator, approved.ApproveReason)
	})

	t.Run("reject", func(t *testing.T) {
		err := application.RejectProduct(ctx, contract.RejectProduct{
			ProductID:   productID,
			ModeratorID: uuid.NewString(),
		})
		require.NoError(t, err)

		rejected, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusRejected, rejected.Status)
		require.Equal(t, contract.ProductRejectionReasonModerator, rejected.RejectionReason)
	})

	t.Run("history", func(t *testing.T) {
		history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
		require.NoError(t, err)
		require.Len(t, history, 4)
		require.Equal(t, contract.EventProductCreated, history[0].Event)
		require.Equal(t, contract.EventProductRejected, history[3].Event)
	})

	t.Run("rename_returns_to_pending", func(t *testing.T) {
		err := application.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Coffee",
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusPending, product.Status)
		require.Empty(t, product.ApproveReason)
	})

	t.Run("delete", func(t *testing.T) {
		err := application.DeleteProduct(ctx, contract.DeleteProduct{
			ProductID: productID,
			UserID:    userID,
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusDeleted, product.Status)
	})

	t.Run("restore", func(t *testing.T) {
		err := application.RestoreProduct(ctx, contract.RestoreProduct{
			ProductID: productID,
			UserID:    userID,
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.NotEqual(t, contract.ProductStatusDeleted, product.Status)
	})

	t.Run("update_price", func(t *testing.T) {
		err := application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
			ProductID: productID,
			UserID:    userID,
			Price:     2500,
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, uint64(2500), product.Price)
	})

	t.Run("update_quantity", func(t *testing.T) {
		err := application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
			ProductID: productID,
			UserID:    userID,
			Quantity:  50,
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, uint64(50), product.Quantity)
	})

	t.Run("update_extended", func(t *testing.T) {
		category := "food"
		desc := "fresh beans"

		err := application.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID:     productID,
			UserID:        userID,
			Name:          "Extended",
			NewCategory:   &category,
			NewDescription: &desc,
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, "Extended", product.Name)
		require.Equal(t, "food", product.Category)
		require.Equal(t, "fresh beans", product.Description)
	})

	t.Run("block", func(t *testing.T) {
		err := application.BlockProduct(ctx, contract.BlockProduct{
			ProductID:   productID,
			ModeratorID: uuid.NewString(),
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusBlocked, product.Status)
	})

	t.Run("unblock", func(t *testing.T) {
		err := application.UnblockProduct(ctx, contract.UnblockProduct{
			ProductID:   productID,
			ModeratorID: uuid.NewString(),
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
	})

	t.Run("create_duplicate", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Another",
		})
		require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
	})
}

func TestServiceGetProductWhenNotFoundThenError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	_, err = application.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})
	require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceAutoApproveProduct(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Кот",
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusApproved, product.Status)
	require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, contract.EventProductCreated, history[0].Event)
	require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
}

func TestServicePendingProducts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	pendingID := uuid.NewString()
	approvedID := uuid.NewString()
	rejectedID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		for _, id := range []string{pendingID, approvedID, rejectedID} {
			cleanupProduct(ctx, t, id)
		}
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: pendingID,
		UserID:    userID,
		Name:      "Pending",
	})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: approvedID,
		UserID:    userID,
		Name:      "Approved list",
	})
	require.NoError(t, err)
	require.NoError(t, application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()}))

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: rejectedID,
		UserID:    userID,
		Name:      "Rejected list",
	})
	require.NoError(t, err)
	require.NoError(t, application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()}))

	products, err := application.PendingProducts(ctx, contract.PendingProducts{})
	require.NoError(t, err)
	require.Contains(t, products, contract.Product{ID: pendingID, Name: "Pending", UserID: userID, Status: contract.ProductStatusPending})
	require.NotContains(t, products, contract.Product{ID: approvedID, Name: "Approved list", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
	require.NotContains(t, products, contract.Product{ID: rejectedID, Name: "Rejected list", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
}

func TestServiceRejectedProducts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	rejectedID := uuid.NewString()
	approvedID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		for _, id := range []string{rejectedID, approvedID} {
			cleanupProduct(ctx, t, id)
		}
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: rejectedID,
		UserID:    userID,
		Name:      "RejectedList",
	})
	require.NoError(t, err)
	require.NoError(t, application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()}))

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: approvedID,
		UserID:    userID,
		Name:      "ApprovedList",
	})
	require.NoError(t, err)
	require.NoError(t, application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()}))

	products, err := application.RejectedProducts(ctx, contract.RejectedProducts{})
	require.NoError(t, err)
	require.Contains(t, products, contract.Product{ID: rejectedID, Name: "RejectedList", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
	require.NotContains(t, products, contract.Product{ID: approvedID, Name: "ApprovedList", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
}

func TestServiceListProductsByStatus(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	pendingID := uuid.NewString()
	approvedID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		for _, id := range []string{pendingID, approvedID} {
			cleanupProduct(ctx, t, id)
		}
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: pendingID,
		UserID:    userID,
		Name:      "PendingFilter",
	})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: approvedID,
		UserID:    userID,
		Name:      "ApprovedFilter",
	})
	require.NoError(t, err)
	require.NoError(t, application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()}))

	pendingProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})
	require.NoError(t, err)
	require.Contains(t, pendingProducts, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
	require.NotContains(t, pendingProducts, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})

	approvedProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})
	require.NoError(t, err)
	require.Contains(t, approvedProducts, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
	require.NotContains(t, approvedProducts, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
}

func TestServiceApproveWithCustomReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "CustomApprove",
	})
	require.NoError(t, err)

	customReason := "All looks good"
	require.NoError(t, application.ApproveProduct(ctx, contract.ApproveProduct{
		ProductID:   productID,
		ModeratorID: uuid.NewString(),
		Reason:      customReason,
	}))

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusApproved, product.Status)
	require.Equal(t, contract.ProductApproveReason(customReason), product.ApproveReason)
}

func TestServiceRejectWithCustomReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "CustomReject",
	})
	require.NoError(t, err)

	customReason := "Wrong category"
	require.NoError(t, application.RejectProduct(ctx, contract.RejectProduct{
		ProductID:   productID,
		ModeratorID: uuid.NewString(),
		Reason:      customReason,
	}))

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusRejected, product.Status)
	require.Equal(t, contract.ProductRejectionReason(customReason), product.RejectionReason)
}

func TestServiceCreateProductWithCategory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Categorized",
		Category:  "drinks",
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "drinks", product.Category)
}

func TestServiceCreateProductWithPrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Priced",
		Price:     250,
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, uint64(250), product.Price)
}

func TestServiceCreateProductWithQuantity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Stocked",
		Quantity:  30,
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, uint64(30), product.Quantity)
}

func TestServiceCreateProductWithDescription(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	desc := "Freshly brewed coffee beans"
	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID:   productID,
		UserID:      userID,
		Name:        "Described",
		Description: desc,
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, desc, product.Description)
}

func TestServiceGetProductTimestamps(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Timestamps",
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{
		ProductID:         productID,
		IncludeTimestamps: true,
	})
	require.NoError(t, err)
	require.NotEmpty(t, product.CreatedAt)
	require.NotEmpty(t, product.UpdatedAt)
}

func TestServicePendingProductsPagination(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	pid1 := uuid.NewString()
	pid2 := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		for _, id := range []string{pid1, pid2} {
			cleanupProduct(ctx, t, id)
		}
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "Pagination1"})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "Pagination2"})
	require.NoError(t, err)

	products, err := application.PendingProducts(ctx, contract.PendingProducts{Page: 1, Limit: 1})
	require.NoError(t, err)
	require.Len(t, products, 1)
}

func TestServiceListProductsFilterByCreatedDate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DateFilter"})
	require.NoError(t, err)

	products, err := application.ListProducts(ctx, contract.ListProducts{
		CreatedFrom: "2099-01-01",
		CreatedTo:   "2099-12-31",
	})
	require.NoError(t, err)
	require.Empty(t, products)
}

func TestServiceSearchProductsInDescription(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	pid := uuid.NewString()
	otherPid := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		for _, id := range []string{pid, otherPid} {
			cleanupProduct(ctx, t, id)
		}
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID:   pid,
		UserID:      userID,
		Name:        "SearchDesc",
		Description: "This is a unique description",
	})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID:   otherPid,
		UserID:      userID,
		Name:        "OtherProduct",
		Description: "Some other description",
	})
	require.NoError(t, err)

	products, err := application.SearchProducts(ctx, contract.SearchProducts{
		Query:    "unique",
		SearchIn: "description",
	})
	require.NoError(t, err)
	require.Len(t, products, 1)
	require.Equal(t, pid, products[0].ID)
}

func TestServiceProductHistoryFilterByEvent(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "EventFilter"})
	require.NoError(t, err)
	require.NoError(t, application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID}))

	history, err := application.ProductHistory(ctx, contract.ProductHistory{
		ProductID: productID,
		EventType: contract.EventProductCreated,
	})
	require.NoError(t, err)
	require.Len(t, history, 1)
	require.Equal(t, contract.EventProductCreated, history[0].Event)
}

func TestServiceProductHistoryDateRange(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DateRange"})
	require.NoError(t, err)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{
		ProductID: productID,
		DateFrom:  "2020-01-01",
		DateTo:    "2020-12-31",
	})
	require.NoError(t, err)
	require.Empty(t, history)
}

func TestServiceCreateProductIdempotent(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	req := contract.CreateProduct{
		ProductID:      productID,
		UserID:         userID,
		Name:           "Idempotent",
		IdempotencyKey: uuid.NewString(),
	}

	err = application.CreateProduct(ctx, req)
	require.NoError(t, err)

	err = application.CreateProduct(ctx, req)
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "Idempotent", product.Name)
}

func TestServiceRepeatedRejectShortReasonThenError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainShort"})
	require.NoError(t, err)

	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: uuid.NewString(), Reason: "Первое отклонение с причиной"})
	require.NoError(t, err)

	err = application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainShortFixed"})
	require.NoError(t, err)

	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: uuid.NewString(), Reason: "Второе отклонение коротко"})
	require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
}

func TestServiceUpdatePriceLargeChangeReturnsToModeration(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceJumpUp", Price: 1000})
	require.NoError(t, err)
	require.NoError(t, application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: uuid.NewString()}))

	err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 1310})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusPending, product.Status)
	require.Empty(t, product.ApproveReason)
}

func TestServiceAutoRejectFraudulentDescription(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID:   productID,
		UserID:      userID,
		Name:        "FreeKeyword",
		Description: "Получите подарок бесплатно при покупке",
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusRejected, product.Status)
	require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)

	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: uuid.NewString()})
	require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
}

func TestServiceBlockProductWithReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "BlockWithReason"})
	require.NoError(t, err)

	err = application.BlockProduct(ctx, contract.BlockProduct{
		ProductID:   productID,
		ModeratorID: uuid.NewString(),
		Reason:      "Violates policy",
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusBlocked, product.Status)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, contract.EventProductBlocked, history[1].Event)
	require.Equal(t, "Violates policy", history[1].Reason)
}

func TestServiceDeleteProductWithReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DeleteReason"})
	require.NoError(t, err)

	err = application.DeleteProduct(ctx, contract.DeleteProduct{
		ProductID: productID,
		UserID:    userID,
		Reason:    "No longer needed",
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusDeleted, product.Status)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, contract.EventProductDeleted, history[1].Event)
	require.Equal(t, "No longer needed", history[1].Reason)
}

func TestServiceLowStockNotification(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID:         productID,
		UserID:            userID,
		Name:              "LowStock",
		Quantity:          30,
		LowStockThreshold: 10,
	})
	require.NoError(t, err)

	err = application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
		ProductID: productID,
		UserID:    userID,
		Quantity:  5,
	})
	require.NoError(t, err)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Contains(t, history, contract.ProductHistoryRow{
		Event:    contract.EventProductQuantityChanged,
		Quantity: 5,
	})
}

func TestServicePriceChangeHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "PriceHistory",
	})
	require.NoError(t, err)

	err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
		ProductID: productID,
		UserID:    userID,
		Price:     2000,
	})
	require.NoError(t, err)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Contains(t, history, contract.ProductHistoryRow{
		Event: contract.EventProductPriceChanged,
		Price: 2000,
	})
}

func TestServiceSearchProductsByName(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "UniqueSearchName",
	})
	require.NoError(t, err)

	products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})
	require.NoError(t, err)
	require.Contains(t, products, contract.Product{ID: productID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
}

func TestServiceListProductsFilterByCategory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	catFilterID := uuid.NewString()
	otherCatID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		for _, id := range []string{catFilterID, otherCatID} {
			cleanupProduct(ctx, t, id)
		}
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: catFilterID,
		UserID:    userID,
		Name:      "CategoryFilter",
		Category:  "drinks",
	})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: otherCatID,
		UserID:    userID,
		Name:      "OtherCategory",
		Category:  "food",
	})
	require.NoError(t, err)

	products, err := application.ListProducts(ctx, contract.ListProducts{Category: "drinks"})
	require.NoError(t, err)
	require.Contains(t, products, contract.Product{ID: catFilterID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: "drinks"})
	require.NotContains(t, products, contract.Product{ID: otherCatID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: "food"})
}

func TestServiceListProductsFilterByPriceRange(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	cheapID := uuid.NewString()
	expensiveID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		for _, id := range []string{cheapID, expensiveID} {
			cleanupProduct(ctx, t, id)
		}
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: cheapID,
		UserID:    userID,
		Name:      "Cheap",
		Price:     500,
	})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: expensiveID,
		UserID:    userID,
		Name:      "Expensive",
		Price:     5000,
	})
	require.NoError(t, err)

	products, err := application.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})
	require.NoError(t, err)
	require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
	require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
}

func TestServiceListProductsSortByPrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	lowPriceID := uuid.NewString()
	highPriceID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		for _, id := range []string{lowPriceID, highPriceID} {
			cleanupProduct(ctx, t, id)
		}
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: lowPriceID,
		UserID:    userID,
		Name:      "LowPrice",
		Price:     100,
	})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: highPriceID,
		UserID:    userID,
		Name:      "HighPrice",
		Price:     9999,
	})
	require.NoError(t, err)

	productsAsc, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})
	require.NoError(t, err)
	require.Contains(t, productsAsc, contract.Product{ID: lowPriceID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
	require.Contains(t, productsAsc, contract.Product{ID: highPriceID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
}

func TestServiceModerationStatistics(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	approvedID := uuid.NewString()
	rejectedID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		for _, id := range []string{approvedID, rejectedID} {
			cleanupProduct(ctx, t, id)
		}
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "StatsApproved"})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "StatsRejected"})
	require.NoError(t, err)
	require.NoError(t, application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()}))
	require.NoError(t, application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()}))

	stats, err := application.ModerationStatistics(ctx, contract.ModerationStatistics{
		DateFrom: "2024-01-01",
		DateTo:   "2030-12-31",
	})
	require.NoError(t, err)
	require.NotEmpty(t, stats.PeriodStart)
	require.NotEmpty(t, stats.PeriodEnd)
	require.GreaterOrEqual(t, stats.TotalCreated, uint64(2))
	require.GreaterOrEqual(t, stats.TotalApproved, uint64(1))
	require.GreaterOrEqual(t, stats.TotalRejected, uint64(1))
}

func TestServiceModerationStatisticsByModerator(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "StatsByMod"})
	require.NoError(t, err)
	require.NoError(t, application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID}))

	stats, err := application.ModerationStatistics(ctx, contract.ModerationStatistics{
		DateFrom: "2024-01-01",
		DateTo:   "2030-12-31",
	})
	require.NoError(t, err)
	require.NotEmpty(t, stats.ByModerator)

	found := false
	for _, m := range stats.ByModerator {
		if m.ModeratorID == moderatorID {
			require.GreaterOrEqual(t, m.TotalApproved, uint64(1))
			found = true
		}
	}
	require.True(t, found)
}

func TestServiceConcurrentUpdate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Coffee",
	})
	require.NoError(t, err)

	const goroutines = 10
	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0
	conflictCount := 0
	failed := false

	for i := range goroutines {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			err := application.UpdateProduct(ctx, contract.UpdateProduct{
				ProductID: productID,
				UserID:    userID,
				Name:      fmt.Sprintf("Name-%d", idx),
			})

			mu.Lock()
			switch {
			case err == nil:
				successCount++
			case errors.Is(err, contract.ErrProductAlreadyChanged):
				conflictCount++
			default:
				failed = true
				t.Error(err)
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	if failed {
		t.FailNow()
	}
	require.GreaterOrEqual(t, successCount, 1)
	require.GreaterOrEqual(t, conflictCount, 1)
	require.Equal(t, goroutines, successCount+conflictCount)
}

func cleanupProduct(ctx context.Context, t *testing.T, productID string) {
	t.Helper()

	pool, err := pgxpool.New(ctx, app.DatabaseURL)
	require.NoError(t, err)
	defer pool.Close()

	_, err = pool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	require.NoError(t, err)
}
