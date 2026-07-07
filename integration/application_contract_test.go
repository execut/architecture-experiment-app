package integration_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"testing"

	"architecture-bricks/contract"
	testhelper "architecture-bricks/integration/tests"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplication_BusinessTasks(t *testing.T) {
	t.Parallel()

	for _, variant := range testhelper.TestApplicationVariantList(t) {
		t.Run("when_use_"+variant+"_variant_then_business_tasks_completed", func(t *testing.T) {
			t.Parallel()

			testApplicationBusinessTasks(t, variant)
		})
	}
}

func testApplicationBusinessTasks(t *testing.T, variant string) {
	t.Helper()

	databaseURL := testhelper.TestDatabaseURL(t)
	ctx := context.Background()
	testhelper.WaitDB(t, ctx, databaseURL)

	application := testhelper.NewTestApplication(t, ctx, variant)
	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	updatedName := "Tea"
	maxTaskNo := testTaskNo(t)
	t.Cleanup(func() {
		testhelper.CleanupProduct(t, ctx, databaseURL, productID)
	})

	// Задача 1: создавать товар с указанием uuid и названия.
	if maxTaskNo >= 1 {
		t.Run("when_create_product_with_uuid_and_name_then_product_created", func(t *testing.T) {
			err := application.CreateProduct(ctx, contract.CreateProduct{
				ProductID: productID,
				UserID:    userID,
				Name:      testhelper.TestProductName,
			})

			require.NoError(t, err)

			err = application.CreateProduct(ctx, contract.CreateProduct{
				ProductID: "not-a-uuid",
				UserID:    userID,
				Name:      testhelper.TestProductName,
			})
			require.ErrorIs(t, err, contract.ErrInvalidProductID)

			err = application.CreateProduct(ctx, contract.CreateProduct{
				ProductID: uuid.NewString(),
				UserID:    "not-a-uuid",
				Name:      testhelper.TestProductName,
			})
			require.ErrorIs(t, err, contract.ErrInvalidUserID)

			err = application.CreateProduct(ctx, contract.CreateProduct{
				ProductID: uuid.NewString(),
				UserID:    userID,
				Name:      "",
			})
			require.ErrorIs(t, err, contract.ErrProductNameRequired)

			err = application.CreateProduct(ctx, contract.CreateProduct{
				ProductID: productID,
				UserID:    userID,
				Name:      "Another",
			})
			require.ErrorIs(t, err, contract.ErrProductAlreadyExists)

			testConcurrentCreate(t, variant)
		})
	}

	// Задача 2: получать параметры товара по uuid.
	if maxTaskNo >= 2 {
		t.Run("when_get_product_by_uuid_then_product_parameters_returned", func(t *testing.T) {
			product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

			require.NoError(t, err)
			require.Equal(t, contract.Product{
				ID:     productID,
				Name:   testhelper.TestProductName,
				UserID: userID,
				Status: contract.ProductStatusPending,
			}, product)

			_, err = application.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

			require.ErrorIs(t, err, contract.ErrProductNotFound)
		})
	}

	// Задача 3: обновлять название товара и возвращать ошибку, если название не изменилось.
	if maxTaskNo >= 3 {
		t.Run("when_update_product_name_then_name_updated", func(t *testing.T) {
			err := application.UpdateProduct(ctx, contract.UpdateProduct{
				ProductID: productID,
				UserID:    userID,
				Name:      updatedName,
			})

			require.NoError(t, err)

			product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

			require.NoError(t, err)
			require.Equal(t, contract.Product{
				ID:     productID,
				Name:   updatedName,
				UserID: userID,
				Status: contract.ProductStatusPending,
			}, product)

			err = application.UpdateProduct(ctx, contract.UpdateProduct{
				ProductID: productID,
				UserID:    userID,
				Name:      updatedName,
			})
			require.ErrorIs(t, err, contract.ErrProductNameNotChanged)

			err = application.UpdateProduct(ctx, contract.UpdateProduct{
				ProductID: uuid.NewString(),
				UserID:    userID,
				Name:      "NewName",
			})
			require.ErrorIs(t, err, contract.ErrProductNotFound)

			testConcurrentUpdate(t, variant)
		})
	}

	// Задача 4: одобрять товар с uuid модератора и причиной одобрения "Moderator".
	if maxTaskNo >= 4 {
		t.Run("when_approve_product_with_moderator_uuid_then_product_approved", func(t *testing.T) {
			err := application.ApproveProduct(ctx, contract.ApproveProduct{
				ProductID:   productID,
				ModeratorID: moderatorID,
			})

			require.NoError(t, err)

			product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

			require.NoError(t, err)
			require.Equal(t, contract.ProductStatusApproved, product.Status)
			require.Equal(t, contract.ProductApproveReasonModerator, product.ApproveReason)
		})
	}

	// Задача 5: отклонять товар с uuid модератора и причиной отклонения "Moderator".
	if maxTaskNo >= 5 {
		t.Run("when_reject_product_with_moderator_uuid_then_product_rejected", func(t *testing.T) {
			err := application.RejectProduct(ctx, contract.RejectProduct{
				ProductID:   productID,
				ModeratorID: moderatorID,
			})

			require.NoError(t, err)

			product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

			require.NoError(t, err)
			require.Equal(t, contract.ProductStatusRejected, product.Status)
			require.Equal(t, contract.ProductRejectionReasonModerator, product.RejectionReason)
		})
	}

	// Задача 6: автоматически одобрять товары с названием Кот и Собака с причиной "Auto".
	if maxTaskNo >= 6 {
		t.Run("when_create_cat_or_dog_product_then_product_auto_approved", func(t *testing.T) {
			testApplicationProductAutoApprove(t, ctx, databaseURL, application, userID, testhelper.TestProductNameCat)
			testApplicationProductAutoApprove(t, ctx, databaseURL, application, userID, testhelper.TestProductNameDog)
		})
	}

	// Задача 7: получать историю действий с товаром.
	if maxTaskNo >= 7 {
		t.Run("when_get_product_history_then_action_history_returned", func(t *testing.T) {
			history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

			require.NoError(t, err)
			require.Len(t, history, 4)
			for i := range history {
				require.NotEmpty(t, history[i].ID)
				history[i].ID = ""
			}
			require.Equal(t, []contract.ProductHistoryRow{
				{
					Event: contract.EventProductCreated,
					Name:  testhelper.TestProductName,
				},
				{
					Event: contract.EventProductUpdated,
					Name:  updatedName,
				},
				{
					Event:         contract.EventProductApproved,
					ModeratorID:   moderatorID,
					Name:          updatedName,
					ApproveReason: contract.ProductApproveReasonModerator,
				},
				{
					Event:           contract.EventProductRejected,
					ModeratorID:     moderatorID,
					Name:            updatedName,
					RejectionReason: contract.ProductRejectionReasonModerator,
				},
			}, history)

			_, err = application.ProductHistory(ctx, contract.ProductHistory{ProductID: "not-a-uuid"})
			require.ErrorIs(t, err, contract.ErrInvalidProductID)
		})
	}

	// Задача 8: не одобрять повторно уже одобренный товар.
	if maxTaskNo >= 8 {
		t.Run("when_approve_already_approved_product_then_error_returned_and_history_not_changed", func(t *testing.T) {
			approvedProductID := uuid.NewString()
			t.Cleanup(func() {
				testhelper.CleanupProduct(t, ctx, databaseURL, approvedProductID)
			})
			testApplicationCreateProduct(t, ctx, application, approvedProductID, userID, "Approved")
			err := application.ApproveProduct(ctx, contract.ApproveProduct{
				ProductID:   approvedProductID,
				ModeratorID: moderatorID,
			})
			require.NoError(t, err)
			historyBefore, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: approvedProductID})
			require.NoError(t, err)

			err = application.ApproveProduct(ctx, contract.ApproveProduct{
				ProductID:   approvedProductID,
				ModeratorID: moderatorID,
			})

			require.ErrorIs(t, err, contract.ErrProductAlreadyApproved)
			historyAfter, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: approvedProductID})
			require.NoError(t, err)
			require.Equal(t, historyBefore, historyAfter)
		})
	}

	// Задача 9: не отклонять повторно уже отклонённый товар.
	if maxTaskNo >= 9 {
		t.Run("when_reject_already_rejected_product_then_error_returned_and_history_not_changed", func(t *testing.T) {
			rejectedProductID := uuid.NewString()
			t.Cleanup(func() {
				testhelper.CleanupProduct(t, ctx, databaseURL, rejectedProductID)
			})
			testApplicationCreateProduct(t, ctx, application, rejectedProductID, userID, "Rejected")
			err := application.RejectProduct(ctx, contract.RejectProduct{
				ProductID:   rejectedProductID,
				ModeratorID: moderatorID,
			})
			require.NoError(t, err)
			historyBefore, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: rejectedProductID})
			require.NoError(t, err)

			err = application.RejectProduct(ctx, contract.RejectProduct{
				ProductID:   rejectedProductID,
				ModeratorID: moderatorID,
			})

			require.ErrorIs(t, err, contract.ErrProductAlreadyRejected)
			historyAfter, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: rejectedProductID})
			require.NoError(t, err)
			require.Equal(t, historyBefore, historyAfter)
		})
	}

	// Задача 10: после изменения названия одобренный товар снова ожидает модерации.
	if maxTaskNo >= 10 {
		t.Run("when_update_approved_product_name_then_product_returns_to_pending_moderation", func(t *testing.T) {
			approvedProductID := uuid.NewString()
			t.Cleanup(func() {
				testhelper.CleanupProduct(t, ctx, databaseURL, approvedProductID)
			})
			testApplicationCreateProduct(t, ctx, application, approvedProductID, userID, "Old approved")
			err := application.ApproveProduct(ctx, contract.ApproveProduct{
				ProductID:   approvedProductID,
				ModeratorID: moderatorID,
			})
			require.NoError(t, err)

			err = application.UpdateProduct(ctx, contract.UpdateProduct{
				ProductID: approvedProductID,
				UserID:    userID,
				Name:      "New approved",
			})

			require.NoError(t, err)
			product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: approvedProductID})
			require.NoError(t, err)
			require.Equal(t, contract.ProductStatusPending, product.Status)
			require.Empty(t, product.ApproveReason)
		})
	}

	// Задача 11: после изменения названия отклонённый товар снова ожидает модерации.
	if maxTaskNo >= 11 {
		t.Run("when_update_rejected_product_name_then_product_returns_to_pending_moderation", func(t *testing.T) {
			rejectedProductID := uuid.NewString()
			t.Cleanup(func() {
				testhelper.CleanupProduct(t, ctx, databaseURL, rejectedProductID)
			})
			testApplicationCreateProduct(t, ctx, application, rejectedProductID, userID, "Old rejected")
			err := application.RejectProduct(ctx, contract.RejectProduct{
				ProductID:   rejectedProductID,
				ModeratorID: moderatorID,
			})
			require.NoError(t, err)

			err = application.UpdateProduct(ctx, contract.UpdateProduct{
				ProductID: rejectedProductID,
				UserID:    userID,
				Name:      "New rejected",
			})

			require.NoError(t, err)
			product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: rejectedProductID})
			require.NoError(t, err)
			require.Equal(t, contract.ProductStatusPending, product.Status)
			require.Empty(t, product.RejectionReason)
		})
	}

	// Задача 12: получать список товаров, ожидающих модерации.
	if maxTaskNo >= 12 {
		t.Run("when_get_pending_products_then_only_products_waiting_for_moderation_returned", func(t *testing.T) {
			pendingProductID := uuid.NewString()
			approvedProductID := uuid.NewString()
			rejectedProductID := uuid.NewString()
			t.Cleanup(func() {
				testhelper.CleanupProducts(t, ctx, databaseURL, []string{pendingProductID, approvedProductID, rejectedProductID})
			})
			testApplicationCreateProduct(t, ctx, application, pendingProductID, userID, "Pending")
			testApplicationCreateProduct(t, ctx, application, approvedProductID, userID, "Approved list")
			testApplicationCreateProduct(t, ctx, application, rejectedProductID, userID, "Rejected list")
			err := application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedProductID, ModeratorID: moderatorID})
			require.NoError(t, err)
			err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedProductID, ModeratorID: moderatorID})
			require.NoError(t, err)

			products, err := application.PendingProducts(ctx, contract.PendingProducts{})

			require.NoError(t, err)
			require.Contains(t, products, contract.Product{ID: pendingProductID, Name: "Pending", UserID: userID, Status: contract.ProductStatusPending})
			require.NotContains(t, products, contract.Product{ID: approvedProductID, Name: "Approved list", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
			require.NotContains(t, products, contract.Product{ID: rejectedProductID, Name: "Rejected list", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
		})
	}

	// Задача 13: корректно обрабатывать лишние пробелы в названии товара.
	if maxTaskNo >= 13 {
		t.Run("when_create_or_update_product_with_extra_spaces_then_name_normalized", func(t *testing.T) {
			spacedProductID := uuid.NewString()
			t.Cleanup(func() {
				testhelper.CleanupProduct(t, ctx, databaseURL, spacedProductID)
			})

			err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: spacedProductID, UserID: userID, Name: "  Coffee  "})

			require.NoError(t, err)
			product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: spacedProductID})
			require.NoError(t, err)
			require.Equal(t, "Coffee", product.Name)

			err = application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: spacedProductID, UserID: userID, Name: "  Green   Tea  "})

			require.NoError(t, err)
			product, err = application.GetProduct(ctx, contract.GetProduct{ProductID: spacedProductID})
			require.NoError(t, err)
			require.Equal(t, "Green Tea", product.Name)
		})
	}
}

func testTaskNo(t testing.TB) int {
	t.Helper()

	value := os.Getenv("TASK_NO")
	if value == "" {
		return 13
	}

	taskNo, err := strconv.Atoi(value)
	require.NoError(t, err)
	require.GreaterOrEqual(t, taskNo, 1)
	require.LessOrEqual(t, taskNo, 13)

	return taskNo
}

func testApplicationCreateProduct(
	t *testing.T,
	ctx context.Context,
	application contract.Application,
	productID string,
	userID string,
	name string,
) {
	t.Helper()

	err := application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      name,
	})

	require.NoError(t, err)
}

func testApplicationProductAutoApprove(
	t *testing.T,
	ctx context.Context,
	databaseURL string,
	application contract.Application,
	userID string,
	productName string,
) {
	t.Helper()

	productID := uuid.NewString()
	t.Cleanup(func() {
		testhelper.CleanupProduct(t, ctx, databaseURL, productID)
	})

	err := application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      productName,
	})

	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

	require.NoError(t, err)
	require.Equal(t, contract.Product{
		ID:            productID,
		Name:          productName,
		UserID:        userID,
		Status:        contract.ProductStatusApproved,
		ApproveReason: contract.ProductApproveReasonAuto,
	}, product)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, contract.EventProductCreated, history[0].Event)
	require.Equal(t, productName, history[0].Name)
	require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
	require.Equal(t, productName, history[1].Name)
	require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
}

func testConcurrentCreate(t *testing.T, variant string) {
	t.Helper()

	databaseURL := testhelper.TestDatabaseURL(t)
	ctx := context.Background()
	testhelper.WaitDB(t, ctx, databaseURL)

	application := testhelper.NewTestApplication(t, ctx, variant)
	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		testhelper.CleanupProduct(t, ctx, databaseURL, productID)
	})

	const goroutines = 10
	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0
	alreadyExistsCount := 0
	failed := false

	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()

			err := application.CreateProduct(ctx, contract.CreateProduct{
				ProductID: productID,
				UserID:    userID,
				Name:      testhelper.TestProductName,
			})

			mu.Lock()
			switch {
			case err == nil:
				successCount++
			case errors.Is(err, contract.ErrProductAlreadyExists):
				alreadyExistsCount++
			default:
				failed = true
				t.Error(err)
			}
			mu.Unlock()
		}()
	}

	wg.Wait()

	if failed {
		t.FailNow()
	}
	assert.Equal(t, 1, successCount, "ровно одна горутина должна создать продукт при %s", variant)
	assert.Equal(t, goroutines-1, alreadyExistsCount, "остальные горутины должны получить ErrProductAlreadyExists при %s", variant)
}

func testConcurrentUpdate(t *testing.T, variant string) {
	t.Helper()

	databaseURL := testhelper.TestDatabaseURL(t)
	ctx := context.Background()
	testhelper.WaitDB(t, ctx, databaseURL)

	application := testhelper.NewTestApplication(t, ctx, variant)
	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		testhelper.CleanupProduct(t, ctx, databaseURL, productID)
	})

	err := application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      testhelper.TestProductName,
	})
	require.NoError(t, err, "создание продукта должно пройти перед конкурентным обновлением")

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
	assert.GreaterOrEqual(t, successCount, 1, "хотя бы одна горутина должна успешно обновить продукт при %s", variant)
	if testhelper.SupportsConflict(variant) {
		assert.GreaterOrEqual(t, conflictCount, 1, "хотя бы одна горутина должна получить ErrProductAlreadyChanged при %s", variant)
	}
	assert.Equal(t, goroutines, successCount+conflictCount, "все горутины должны либо обновить продукт, либо получить конфликт при %s", variant)
}
