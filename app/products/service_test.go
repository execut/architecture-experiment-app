package products_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"architecture-bricks/app/products"
	"architecture-bricks/contract"
)

const testDatabaseURL = "postgres://postgres@localhost:15433/products?sslmode=disable"

func TestProductLifecycle(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	t.Run("when_create_product_then_created", func(t *testing.T) {
		err := service.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Coffee",
		})

		require.NoError(t, err)
	})

	t.Run("when_get_product_then_parameters_returned", func(t *testing.T) {
		product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.Product{
			ID:     productID,
			Name:   "Coffee",
			UserID: userID,
			Status: contract.ProductStatusPending,
		}, product)
	})

	t.Run("when_update_name_then_name_updated", func(t *testing.T) {
		err := service.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Tea",
		})

		require.NoError(t, err)

		product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, "Tea", product.Name)
	})

	t.Run("when_approve_then_product_approved", func(t *testing.T) {
		moderatorID := uuid.NewString()

		err := service.ApproveProduct(ctx, contract.ApproveProduct{
			ProductID:   productID,
			ModeratorID: moderatorID,
		})

		require.NoError(t, err)

		product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusApproved, product.Status)
		require.Equal(t, contract.ProductApproveReasonModerator, product.ApproveReason)
	})

	t.Run("when_update_approved_product_then_status_pending", func(t *testing.T) {
		approvedID := uuid.NewString()
		t.Cleanup(func() {
			cleanupProduct(ctx, approvedID)
		})
		moderatorID := uuid.NewString()

		err := service.CreateProduct(ctx, contract.CreateProduct{
			ProductID: approvedID,
			UserID:    userID,
			Name:      "Old approved",
		})
		require.NoError(t, err)

		err = service.ApproveProduct(ctx, contract.ApproveProduct{
			ProductID:   approvedID,
			ModeratorID: moderatorID,
		})
		require.NoError(t, err)

		err = service.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: approvedID,
			UserID:    userID,
			Name:      "New approved",
		})
		require.NoError(t, err)

		product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: approvedID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusPending, product.Status)
		require.Empty(t, product.ApproveReason)
	})

	t.Run("when_update_rejected_product_then_status_pending", func(t *testing.T) {
		rejectedID := uuid.NewString()
		t.Cleanup(func() {
			cleanupProduct(ctx, rejectedID)
		})
		moderatorID := uuid.NewString()

		err := service.CreateProduct(ctx, contract.CreateProduct{
			ProductID: rejectedID,
			UserID:    userID,
			Name:      "Old rejected",
		})
		require.NoError(t, err)

		err = service.RejectProduct(ctx, contract.RejectProduct{
			ProductID:   rejectedID,
			ModeratorID: moderatorID,
		})
		require.NoError(t, err)

		err = service.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: rejectedID,
			UserID:    userID,
			Name:      "New rejected",
		})
		require.NoError(t, err)

		product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: rejectedID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusPending, product.Status)
		require.Empty(t, product.RejectionReason)
	})

	t.Run("when_reject_then_product_rejected", func(t *testing.T) {
		moderatorID := uuid.NewString()

		err := service.RejectProduct(ctx, contract.RejectProduct{
			ProductID:   productID,
			ModeratorID: moderatorID,
		})

		require.NoError(t, err)

		product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusRejected, product.Status)
		require.Equal(t, contract.ProductRejectionReasonModerator, product.RejectionReason)
	})
}

func TestGetProductNotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	_, err = service.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

	require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestUpdateProductErrors(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Coffee",
	})
	require.NoError(t, err)

	t.Run("when_name_unchanged_then_error", func(t *testing.T) {
		err := service.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Coffee",
		})

		require.ErrorIs(t, err, contract.ErrProductNameNotChanged)
	})

	t.Run("when_product_not_found_then_error", func(t *testing.T) {
		err := service.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: uuid.NewString(),
			UserID:    userID,
			Name:      "NewName",
		})

		require.ErrorIs(t, err, contract.ErrProductNotFound)
	})
}

func TestCreateProductAlreadyExists(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Coffee",
	})
	require.NoError(t, err)

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Tea",
	})

	require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}

func TestServiceStubMethods(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	userID := uuid.NewString()
	productID := uuid.NewString()

	t.Run("when_call_stub_query_methods_then_no_error", func(t *testing.T) {
		_ = userID
		_, err := service.PendingProducts(ctx, contract.PendingProducts{})
		require.NoError(t, err)

		_, err = service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
		require.NoError(t, err)
	})
}

func TestCreateProductAutoApprove(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	for _, name := range []string{"Кот", "Собака"} {
		productID := uuid.NewString()
		userID := uuid.NewString()
		t.Cleanup(func() {
			cleanupProduct(ctx, productID)
		})

		err := service.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      name,
		})
		require.NoError(t, err)

		product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusApproved, product.Status)
		require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)

		history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
		require.NoError(t, err)
		require.Len(t, history, 2)
		require.Equal(t, contract.EventProductCreated, history[0].Event)
		require.Equal(t, name, history[0].Name)
		require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
		require.Equal(t, name, history[1].Name)
		require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
	}
}

func TestProductHistoryFull(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Coffee",
	})
	require.NoError(t, err)

	err = service.UpdateProduct(ctx, contract.UpdateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Tea",
	})
	require.NoError(t, err)

	err = service.ApproveProduct(ctx, contract.ApproveProduct{
		ProductID:   productID,
		ModeratorID: moderatorID,
	})
	require.NoError(t, err)

	err = service.RejectProduct(ctx, contract.RejectProduct{
		ProductID:   productID,
		ModeratorID: moderatorID,
	})
	require.NoError(t, err)

	history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Len(t, history, 4)

	for i := range history {
		require.NotEmpty(t, history[i].ID)
		history[i].ID = ""
	}

	require.Equal(t, []contract.ProductHistoryRow{
		{Event: contract.EventProductCreated, Name: "Coffee"},
		{Event: contract.EventProductUpdated, Name: "Tea"},
		{Event: contract.EventProductApproved, ModeratorID: moderatorID, Name: "Tea", ApproveReason: contract.ProductApproveReasonModerator},
		{Event: contract.EventProductRejected, ModeratorID: moderatorID, Name: "Tea", RejectionReason: contract.ProductRejectionReasonModerator},
	}, history)
}

func TestProductHistoryInvalidID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	_, err = service.ProductHistory(ctx, contract.ProductHistory{ProductID: "not-a-uuid"})

	require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestPendingProducts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	pendingID := uuid.NewString()
	approvedID := uuid.NewString()
	rejectedID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, pendingID)
		cleanupProduct(ctx, approvedID)
		cleanupProduct(ctx, rejectedID)
	})

	for _, id := range []string{pendingID, approvedID, rejectedID} {
		err := service.CreateProduct(ctx, contract.CreateProduct{
			ProductID: id,
			UserID:    userID,
			Name:      "List",
		})
		require.NoError(t, err)
	}

	err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID})
	require.NoError(t, err)

	err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: moderatorID})
	require.NoError(t, err)

	products, err := service.PendingProducts(ctx, contract.PendingProducts{})
	require.NoError(t, err)

	require.Contains(t, products, contract.Product{ID: pendingID, Name: "List", UserID: userID, Status: contract.ProductStatusPending})
	require.NotContains(t, products, contract.Product{ID: approvedID, Name: "List", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
	require.NotContains(t, products, contract.Product{ID: rejectedID, Name: "List", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
}

func TestProductNameNormalization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "  Coffee  ",
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "Coffee", product.Name)

	err = service.UpdateProduct(ctx, contract.UpdateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "  Green   Tea  ",
	})
	require.NoError(t, err)

	product, err = service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "Green Tea", product.Name)
}

func TestDeleteProduct(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "ToDelete",
	})
	require.NoError(t, err)

	err = service.DeleteProduct(ctx, contract.DeleteProduct{
		ProductID: productID,
		UserID:    userID,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusDeleted, product.Status)
}

func TestRestoreProduct(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "ToRestore",
	})
	require.NoError(t, err)

	err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
	require.NoError(t, err)

	err = service.RestoreProduct(ctx, contract.RestoreProduct{ProductID: productID, UserID: userID})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusPending, product.Status)
}

func TestRejectedProducts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	rejectedID := uuid.NewString()
	approvedID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, rejectedID)
		cleanupProduct(ctx, approvedID)
	})

	for _, id := range []string{rejectedID, approvedID} {
		err := service.CreateProduct(ctx, contract.CreateProduct{
			ProductID: id,
			UserID:    userID,
			Name:      "List",
		})
		require.NoError(t, err)
	}

	err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: moderatorID})
	require.NoError(t, err)

	err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID})
	require.NoError(t, err)

	products, err := service.RejectedProducts(ctx, contract.RejectedProducts{})
	require.NoError(t, err)

	require.Contains(t, products, contract.Product{ID: rejectedID, Name: "List", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
	require.NotContains(t, products, contract.Product{ID: approvedID, Name: "List", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
}

func TestListProductsByStatus(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	pendingID := uuid.NewString()
	approvedID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, pendingID)
		cleanupProduct(ctx, approvedID)
	})

	for _, id := range []string{pendingID, approvedID} {
		err := service.CreateProduct(ctx, contract.CreateProduct{
			ProductID: id,
			UserID:    userID,
			Name:      "Filter",
		})
		require.NoError(t, err)
	}

	err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID})
	require.NoError(t, err)

	pending, err := service.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})
	require.NoError(t, err)
	require.Contains(t, pending, contract.Product{ID: pendingID, Name: "Filter", UserID: userID, Status: contract.ProductStatusPending})
	require.NotContains(t, pending, contract.Product{ID: approvedID, Name: "Filter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})

	approved, err := service.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})
	require.NoError(t, err)
	require.Contains(t, approved, contract.Product{ID: approvedID, Name: "Filter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
	require.NotContains(t, approved, contract.Product{ID: pendingID, Name: "Filter", UserID: userID, Status: contract.ProductStatusPending})
}

func TestApproveProductCustomReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "CustomApprove",
	})
	require.NoError(t, err)

	customReason := "All looks good"
	err = service.ApproveProduct(ctx, contract.ApproveProduct{
		ProductID:   productID,
		ModeratorID: moderatorID,
		Reason:      customReason,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusApproved, product.Status)
	require.Equal(t, contract.ProductApproveReason(customReason), product.ApproveReason)
}

func TestRejectProductCustomReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "CustomReject",
	})
	require.NoError(t, err)

	customReason := "Wrong category"
	err = service.RejectProduct(ctx, contract.RejectProduct{
		ProductID:   productID,
		ModeratorID: moderatorID,
		Reason:      customReason,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusRejected, product.Status)
	require.Equal(t, contract.ProductRejectionReason(customReason), product.RejectionReason)
}

func TestCreateProductWithCategory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	category := "Drinks"
	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Categorized",
		Category:  category,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, category, product.Category)
}

func TestCreateProductWithPrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	price := uint64(150)
	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Priced",
		Price:     price,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, price, product.Price)
}

func TestCreateProductWithQuantity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	quantity := uint64(10)
	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Stocked",
		Quantity:  quantity,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, quantity, product.Quantity)
}

func TestUpdateProductPrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "PriceUpdate",
		Price:     100,
	})
	require.NoError(t, err)

	newPrice := uint64(2500)
	err = service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
		ProductID: productID,
		UserID:    userID,
		Price:     newPrice,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, newPrice, product.Price)
}

func TestUpdateProductQuantity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "QuantityUpdate",
		Quantity:  5,
	})
	require.NoError(t, err)

	newQuantity := uint64(50)
	err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
		ProductID: productID,
		UserID:    userID,
		Quantity:  newQuantity,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, newQuantity, product.Quantity)
}

func TestLowStockEventInHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID:         productID,
		UserID:            userID,
		Name:              "LowStock",
		Quantity:          20,
		LowStockThreshold: 10,
	})
	require.NoError(t, err)

	err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
		ProductID: productID,
		UserID:    userID,
		Quantity:  5,
	})
	require.NoError(t, err)

	history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Contains(t, history, contract.ProductHistoryRow{
		Event:    contract.EventProductQuantityChanged,
		Quantity: 5,
	})
}

func TestPriceChangeEventInHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "PriceHistory",
		Price:     100,
	})
	require.NoError(t, err)

	err = service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
		ProductID: productID,
		UserID:    userID,
		Price:     2000,
	})
	require.NoError(t, err)

	history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Contains(t, history, contract.ProductHistoryRow{
		Event: contract.EventProductPriceChanged,
		Price: 2000,
	})
}

func TestQuantityChangeEventInHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "QuantityHistory",
		Quantity:  5,
	})
	require.NoError(t, err)

	err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
		ProductID: productID,
		UserID:    userID,
		Quantity:  75,
	})
	require.NoError(t, err)

	history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Contains(t, history, contract.ProductHistoryRow{
		Event:    contract.EventProductQuantityChanged,
		Quantity: 75,
	})
}

func TestFullProductHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "FullHistory",
	})
	require.NoError(t, err)

	err = service.UpdateProduct(ctx, contract.UpdateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "FullHistoryUpdated",
	})
	require.NoError(t, err)

	history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(history), 2)
	require.Equal(t, contract.EventProductCreated, history[0].Event)
	require.Equal(t, contract.EventProductUpdated, history[1].Event)
}

func TestBlockProduct(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "ToBlock",
	})
	require.NoError(t, err)

	err = service.BlockProduct(ctx, contract.BlockProduct{
		ProductID:   productID,
		ModeratorID: moderatorID,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusBlocked, product.Status)
}

func TestUnblockProduct(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "ToUnblock",
	})
	require.NoError(t, err)

	err = service.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: moderatorID})
	require.NoError(t, err)

	err = service.UnblockProduct(ctx, contract.UnblockProduct{ProductID: productID, ModeratorID: moderatorID})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
}

func TestSearchProductsByName(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "UniqueSearchName",
	})
	require.NoError(t, err)

	products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})
	require.NoError(t, err)

	require.Contains(t, products, contract.Product{ID: productID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
}

func TestListProductsByCategory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	catID := uuid.NewString()
	otherID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, catID)
		cleanupProduct(ctx, otherID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: catID,
		UserID:    userID,
		Name:      "CategoryFilter",
		Category:  "Drinks",
	})
	require.NoError(t, err)

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: otherID,
		UserID:    userID,
		Name:      "OtherCategory",
		Category:  "Snacks",
	})
	require.NoError(t, err)

	products, err := service.ListProducts(ctx, contract.ListProducts{Category: "Drinks"})
	require.NoError(t, err)

	require.Contains(t, products, contract.Product{ID: catID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: "Drinks"})
	require.NotContains(t, products, contract.Product{ID: otherID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: "Snacks"})
}

func TestListProductsByPriceRange(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	cheapID := uuid.NewString()
	expensiveID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, cheapID)
		cleanupProduct(ctx, expensiveID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: cheapID, UserID: userID, Name: "Cheap", Price: 500})
	require.NoError(t, err)

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: expensiveID, UserID: userID, Name: "Expensive", Price: 5000})
	require.NoError(t, err)

	products, err := service.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})
	require.NoError(t, err)

	require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
	require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
}

func TestListProductsSortByPrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	lowID := uuid.NewString()
	highID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, lowID)
		cleanupProduct(ctx, highID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: lowID, UserID: userID, Name: "LowPrice", Price: 100})
	require.NoError(t, err)

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: highID, UserID: userID, Name: "HighPrice", Price: 9999})
	require.NoError(t, err)

	productsAsc, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})
	require.NoError(t, err)

	require.Contains(t, productsAsc, contract.Product{ID: lowID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
	require.Contains(t, productsAsc, contract.Product{ID: highID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
}

func TestListProductsSortByCreatedAt(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	oldID := uuid.NewString()
	newID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, oldID)
		cleanupProduct(ctx, newID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: oldID, UserID: userID, Name: "OldProduct"})
	require.NoError(t, err)

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: newID, UserID: userID, Name: "NewProduct"})
	require.NoError(t, err)

	products, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})
	require.NoError(t, err)

	require.Contains(t, products, contract.Product{ID: oldID, Name: "OldProduct", UserID: userID, Status: contract.ProductStatusPending})
	require.Contains(t, products, contract.Product{ID: newID, Name: "NewProduct", UserID: userID, Status: contract.ProductStatusPending})
}

func TestModerationStatistics(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	approvedID := uuid.NewString()
	rejectedID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, approvedID)
		cleanupProduct(ctx, rejectedID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "StatsApproved"})
	require.NoError(t, err)

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "StatsRejected"})
	require.NoError(t, err)

	err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID})
	require.NoError(t, err)

	err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: moderatorID})
	require.NoError(t, err)

	stats, err := service.ModerationStatistics(ctx, contract.ModerationStatistics{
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

func TestCreateProductRequirePriceQuantity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	t.Run("when_require_price_and_zero_price_then_error", func(t *testing.T) {
		err := service.CreateProduct(ctx, contract.CreateProduct{
			ProductID:            uuid.NewString(),
			UserID:               uuid.NewString(),
			Name:                 "NoPrice",
			RequirePriceQuantity: true,
			Price:                0,
			Quantity:             100,
		})

		require.ErrorIs(t, err, contract.ErrProductPriceRequired)
	})
}

func TestCreateProductWithDescription(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	desc := "Freshly brewed coffee beans"
	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID:   productID,
		UserID:      userID,
		Name:        "Described",
		Description: desc,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, desc, product.Description)
}

func TestUpdateProductExtended(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "ExtendedUpdate",
	})
	require.NoError(t, err)

	newCategory := "Food"
	newPrice := uint64(2500)
	err = service.UpdateProduct(ctx, contract.UpdateProduct{
		ProductID:   productID,
		UserID:      userID,
		Name:        "Updated",
		NewCategory: &newCategory,
		NewPrice:    &newPrice,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "Updated", product.Name)
	require.Equal(t, "Food", product.Category)
	require.Equal(t, uint64(2500), product.Price)
}

func TestPendingProductsPagination(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	pid1 := uuid.NewString()
	pid2 := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, pid1)
		cleanupProduct(ctx, pid2)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "Pagination1"})
	require.NoError(t, err)

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "Pagination2"})
	require.NoError(t, err)

	products, err := service.PendingProducts(ctx, contract.PendingProducts{Page: 1, Limit: 1})
	require.NoError(t, err)
	require.Len(t, products, 1)
}

func TestListProductsFilterByCreatedDate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DateFilter"})
	require.NoError(t, err)

	products, err := service.ListProducts(ctx, contract.ListProducts{
		CreatedFrom: "2099-01-01",
		CreatedTo:   "2099-12-31",
	})
	require.NoError(t, err)
	require.Empty(t, products)
}

func TestSearchProductsInDescription(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	pid := uuid.NewString()
	otherPid := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, pid)
		cleanupProduct(ctx, otherPid)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID:   pid,
		UserID:      userID,
		Name:        "SearchDesc",
		Description: "This is a unique description",
	})
	require.NoError(t, err)

	err = service.CreateProduct(ctx, contract.CreateProduct{
		ProductID:   otherPid,
		UserID:      userID,
		Name:        "OtherProduct",
		Description: "Some other description",
	})
	require.NoError(t, err)

	products, err := service.SearchProducts(ctx, contract.SearchProducts{
		Query:    "unique",
		SearchIn: "description",
	})
	require.NoError(t, err)
	require.Len(t, products, 1)
	require.Equal(t, pid, products[0].ID)
}

func TestSearchProductsCaseInsensitive(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	pid := uuid.NewString()
	otherPid := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, pid)
		cleanupProduct(ctx, otherPid)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "CaseSensitive"})
	require.NoError(t, err)

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: otherPid, UserID: userID, Name: "OtherProduct"})
	require.NoError(t, err)

	products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "casesensitive"})
	require.NoError(t, err)
	require.Len(t, products, 1)
	require.Equal(t, pid, products[0].ID)
}

func TestProductHistoryFilterByEventType(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "EventFilter"})
	require.NoError(t, err)

	err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
	require.NoError(t, err)

	history, err := service.ProductHistory(ctx, contract.ProductHistory{
		ProductID: productID,
		EventType: contract.EventProductCreated,
	})
	require.NoError(t, err)
	require.Len(t, history, 1)
	require.Equal(t, contract.EventProductCreated, history[0].Event)
}

func TestBlockProductWithReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "BlockWithReason"})
	require.NoError(t, err)

	err = service.BlockProduct(ctx, contract.BlockProduct{
		ProductID:   productID,
		ModeratorID: moderatorID,
		Reason:      "Violates policy",
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusBlocked, product.Status)

	history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, contract.EventProductBlocked, history[1].Event)
	require.Equal(t, "Violates policy", history[1].Reason)
}

func TestDeleteProductWithReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DeleteReason"})
	require.NoError(t, err)

	err = service.DeleteProduct(ctx, contract.DeleteProduct{
		ProductID: productID,
		UserID:    userID,
		Reason:    "No longer needed",
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusDeleted, product.Status)

	history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, contract.EventProductDeleted, history[1].Event)
	require.Equal(t, "No longer needed", history[1].Reason)
}

func TestModerationStatisticsByModerator(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "StatsByMod"})
	require.NoError(t, err)

	err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})
	require.NoError(t, err)

	stats, err := service.ModerationStatistics(ctx, contract.ModerationStatistics{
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

func TestProductHistoryDateRange(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DateRange"})
	require.NoError(t, err)

	history, err := service.ProductHistory(ctx, contract.ProductHistory{
		ProductID: productID,
		DateFrom:  "2020-01-01",
		DateTo:    "2020-12-31",
	})
	require.NoError(t, err)
	require.Empty(t, history)
}

func TestUpdateProductOnlyCategory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "CatOnly", Category: "Old"})
	require.NoError(t, err)

	newCategory := "New"
	err = service.UpdateProduct(ctx, contract.UpdateProduct{
		ProductID:   productID,
		UserID:      userID,
		NewCategory: &newCategory,
	})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "New", product.Category)
}

func TestCreateProductIdempotency(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	params := contract.CreateProduct{
		ProductID:      productID,
		UserID:         userID,
		Name:           "Idempotent",
		IdempotencyKey: "key-42",
	}

	err = service.CreateProduct(ctx, params)
	require.NoError(t, err)

	err = service.CreateProduct(ctx, params)
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "Idempotent", product.Name)
}

func TestAutoApproveNotAppliedForHighPrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	t.Run("when_cat_with_price_6000_then_not_auto_approved", func(t *testing.T) {
		productID := uuid.NewString()
		userID := uuid.NewString()
		t.Cleanup(func() {
			cleanupProduct(ctx, productID)
		})

		err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Кот", Price: 6000})
		require.NoError(t, err)

		product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusPending, product.Status)
		require.Empty(t, product.ApproveReason)
	})

	t.Run("when_cat_with_price_5000_then_auto_approved", func(t *testing.T) {
		productID := uuid.NewString()
		userID := uuid.NewString()
		t.Cleanup(func() {
			cleanupProduct(ctx, productID)
		})

		err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Кот", Price: 5000})
		require.NoError(t, err)

		product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusApproved, product.Status)
		require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)
	})
}

func TestRejectAgain(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	t.Run("when_reject_again_short_reason_then_error", func(t *testing.T) {
		productID := uuid.NewString()
		userID := uuid.NewString()
		moderatorID := uuid.NewString()
		t.Cleanup(func() {
			cleanupProduct(ctx, productID)
		})

		err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainShort"})
		require.NoError(t, err)

		err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Первое отклонение с причиной"})
		require.NoError(t, err)

		err = service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainShortFixed"})
		require.NoError(t, err)

		err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Второе отклонение коротко"})

		require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
	})

	t.Run("when_reject_again_long_reason_then_rejected", func(t *testing.T) {
		productID := uuid.NewString()
		userID := uuid.NewString()
		moderatorID := uuid.NewString()
		t.Cleanup(func() {
			cleanupProduct(ctx, productID)
		})

		err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainFifty"})
		require.NoError(t, err)

		err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Первое отклонение с причиной"})
		require.NoError(t, err)

		err = service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainFiftyFixed"})
		require.NoError(t, err)

		longReason := "Причина отклонения должна содержать не менее пятидесяти символов."
		err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: longReason})
		require.NoError(t, err)

		product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusRejected, product.Status)
		require.Equal(t, contract.ProductRejectionReason(longReason), product.RejectionReason)
	})
}

func TestUpdatePriceOver30PercentReturnsToModeration(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceJumpUp", Price: 1000})
	require.NoError(t, err)

	err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})
	require.NoError(t, err)

	err = service.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 1310})
	require.NoError(t, err)

	product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusPending, product.Status)
	require.Empty(t, product.ApproveReason)
}

func TestAutoRejectFraudulentDescription(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	service, err := products.NewService(ctx, testDatabaseURL)
	require.NoError(t, err)

	t.Run("when_create_with_free_keyword_then_auto_rejected", func(t *testing.T) {
		productID := uuid.NewString()
		userID := uuid.NewString()
		t.Cleanup(func() {
			cleanupProduct(ctx, productID)
		})

		err := service.CreateProduct(ctx, contract.CreateProduct{
			ProductID:   productID,
			UserID:      userID,
			Name:        "FreeKeyword",
			Description: "Получите подарок бесплатно при покупке",
		})
		require.NoError(t, err)

		product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusRejected, product.Status)
		require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
	})

	t.Run("when_approve_auto_rejected_then_error", func(t *testing.T) {
		productID := uuid.NewString()
		userID := uuid.NewString()
		moderatorID := uuid.NewString()
		t.Cleanup(func() {
			cleanupProduct(ctx, productID)
		})

		err := service.CreateProduct(ctx, contract.CreateProduct{
			ProductID:   productID,
			UserID:      userID,
			Name:        "NoManualApprove",
			Description: "Товар бесплатно",
		})
		require.NoError(t, err)

		err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})

		require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
	})
}

func cleanupProduct(ctx context.Context, productID string) {
	conn, err := pgx.Connect(ctx, testDatabaseURL)
	if err != nil {
		return
	}
	defer conn.Close(ctx)

	_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
}
