package products_test

import (
    "context"
    "testing"

    "architecture-bricks/app/products"
    testhelper "architecture-bricks/app/products/tests_common"
    "architecture-bricks/app/products/tests_common/mocks"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
    "go.uber.org/mock/gomock"
)

func TestServiceCreateProduct_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: "not-a-uuid",
        UserID:    uuid.NewString(),
        Name:      testhelper.TestProductName,
    })

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceCreateProduct_WhenInvalidUserID_ThenErrInvalidUserID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: uuid.NewString(),
        UserID:    "not-a-uuid",
        Name:      testhelper.TestProductName,
    })

    require.ErrorIs(t, err, contract.ErrInvalidUserID)
}

func TestServiceCreateProduct_WhenNameEmpty_ThenErrProductNameRequired(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: uuid.NewString(),
        UserID:    uuid.NewString(),
        Name:      "",
    })

    require.ErrorIs(t, err, contract.ErrProductNameRequired)
}

func TestServiceCreateProduct_WhenValidParams_ThenRepositoryCreateCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    repository.EXPECT().Create(gomock.Any(), productID, userID, testhelper.TestProductName, "", "", "", uint64(0), uint64(0), 1,
        contract.ProductStatusPending, contract.ProductApproveReason(""), contract.ProductRejectionReason("")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductCreated, gomock.Any()).Return(nil)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testhelper.TestProductName,
    })

    require.NoError(t, err)
}

func TestServiceGetProduct_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    _, err = service.GetProduct(context.Background(), contract.GetProduct{ProductID: "not-a-uuid"})

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceGetProduct_WhenValidParams_ThenRepositoryGetCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)

    product, err := service.GetProduct(context.Background(), contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, productID, product.ID)
    require.Equal(t, testhelper.TestProductName, product.Name)
    require.Equal(t, contract.ProductStatusPending, product.Status)
}

func TestServiceUpdateProduct_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
        ProductID: "not-a-uuid",
        UserID:    uuid.NewString(),
        Name:      "Tea",
    })

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceUpdateProduct_WhenNameEmpty_ThenErrProductNameRequired(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
        ProductID: uuid.NewString(),
        UserID:    uuid.NewString(),
        Name:      "",
    })

    require.ErrorIs(t, err, contract.ErrProductNameRequired)
}

func TestServiceUpdateProduct_WhenRepositoryGetNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{}, 0, contract.ErrProductNotFound)

    err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      "Tea",
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceUpdateProduct_WhenNameNotChanged_ThenErrProductNameNotChanged(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)

    err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      testhelper.TestProductName,
    })

    require.ErrorIs(t, err, contract.ErrProductNameNotChanged)
}

func TestServiceUpdateProduct_WhenValidParams_ThenRepositoryUpdateNameCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().UpdateName(gomock.Any(), productID, "Tea", 1, contract.ProductStatusPending, nil, nil, nil, nil).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductUpdated, gomock.Any()).Return(nil)

    err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Tea",
    })

    require.NoError(t, err)
}

func TestServiceApproveProduct_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
        ProductID:   "not-a-uuid",
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceApproveProduct_WhenProductNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{}, 0, contract.ErrProductNotFound)

    err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceApproveProduct_WhenValidParams_ThenRepositoryApproveCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().Approve(gomock.Any(), productID, 1, contract.ProductApproveReasonModerator).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductApproved, gomock.Any()).Return(nil)

    err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.NoError(t, err)
}

func TestServiceApproveProduct_WhenAlreadyApproved_ThenErrProductAlreadyApproved(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:            productID,
        Name:          testhelper.TestProductName,
        Status:        contract.ProductStatusApproved,
        ApproveReason: contract.ProductApproveReasonModerator,
    }, 1, nil)

    err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyApproved)
}

func TestServiceRejectProduct_WhenAlreadyRejected_ThenErrProductAlreadyRejected(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:              productID,
        Name:            testhelper.TestProductName,
        Status:          contract.ProductStatusRejected,
        RejectionReason: contract.ProductRejectionReasonModerator,
    }, 1, nil)

    err = service.RejectProduct(context.Background(), contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyRejected)
}

func TestServiceUpdateProduct_WhenApprovedProductEdited_ThenResetToPending(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:            productID,
        Name:          "Old approved",
        Status:        contract.ProductStatusApproved,
        ApproveReason: contract.ProductApproveReasonModerator,
    }, 1, nil)
    repository.EXPECT().UpdateName(gomock.Any(), productID, "New approved", 1,
        contract.ProductStatusPending, nil, nil, nil, nil).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductUpdated, gomock.Any()).Return(nil)

    err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      "New approved",
    })

    require.NoError(t, err)
}

func TestServiceUpdateProduct_WhenRejectedProductEdited_ThenResetToPending(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:              productID,
        Name:            "Old rejected",
        Status:          contract.ProductStatusRejected,
        RejectionReason: contract.ProductRejectionReasonModerator,
    }, 1, nil)
    repository.EXPECT().UpdateName(gomock.Any(), productID, "New rejected", 1,
        contract.ProductStatusPending, nil, nil, nil, nil).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductUpdated, gomock.Any()).Return(nil)

    err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      "New rejected",
    })

    require.NoError(t, err)
}

func TestServiceRejectedProducts_ThenRepositoryListByStatusCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().ListByStatus(gomock.Any(), contract.ProductStatusRejected).Return([]contract.Product{
        {ID: productID, Name: "Rejected", Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator},
    }, nil)

    productsList, err := service.RejectedProducts(context.Background(), contract.RejectedProducts{})

    require.NoError(t, err)
    require.Len(t, productsList, 1)
    require.Equal(t, productID, productsList[0].ID)
    require.Equal(t, contract.ProductStatusRejected, productsList[0].Status)
}

func TestServiceListProducts_WhenStatusFilter_ThenRepositoryListByStatusCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().ListByStatus(gomock.Any(), contract.ProductStatusApproved).Return([]contract.Product{
        {ID: productID, Name: "Approved", Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator},
    }, nil)

    productsList, err := service.ListProducts(context.Background(), contract.ListProducts{Status: contract.ProductStatusApproved})

    require.NoError(t, err)
    require.Len(t, productsList, 1)
    require.Equal(t, productID, productsList[0].ID)
    require.Equal(t, contract.ProductStatusApproved, productsList[0].Status)
}

func TestServiceCreateProduct_WhenCategoryProvided_ThenRepositoryCreateWithCategory(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Create(gomock.Any(), productID, gomock.Any(), "Categorized", "Drinks", "", "", uint64(0), uint64(0), 1,
        contract.ProductStatusPending, contract.ProductApproveReason(""), contract.ProductRejectionReason("")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductCreated, gomock.Any()).Return(nil)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      "Categorized",
        Category:  "Drinks",
    })

    require.NoError(t, err)
}

func TestServiceCreateProduct_WhenPriceProvided_ThenRepositoryCreateWithPrice(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Create(gomock.Any(), productID, gomock.Any(), "Priced", "", "", "", uint64(1500), uint64(0), 1,
        contract.ProductStatusPending, contract.ProductApproveReason(""), contract.ProductRejectionReason("")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductCreated, gomock.Any()).Return(nil)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      "Priced",
        Price:     1500,
    })

    require.NoError(t, err)
}

func TestServiceCreateProduct_WhenQuantityProvided_ThenRepositoryCreateWithQuantity(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Create(gomock.Any(), productID, gomock.Any(), "Stocked", "", "", "", uint64(0), uint64(10), 1,
        contract.ProductStatusPending, contract.ProductApproveReason(""), contract.ProductRejectionReason("")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductCreated, gomock.Any()).Return(nil)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      "Stocked",
        Quantity:  10,
    })

    require.NoError(t, err)
}

func TestServiceUpdateProductPrice_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
        ProductID: "not-a-uuid",
        UserID:    uuid.NewString(),
        Price:     2500,
    })

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceUpdateProductPrice_WhenProductNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{}, 0, contract.ErrProductNotFound)

    err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Price:     2500,
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceUpdateProductPrice_WhenValidParams_ThenRepositoryUpdatePriceCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().UpdatePrice(gomock.Any(), productID, uint64(2500), 1, false).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductPriceChanged, gomock.Any()).Return(nil)

    err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Price:     2500,
    })

    require.NoError(t, err)
}

func TestServiceUpdateProductQuantity_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.UpdateProductQuantity(context.Background(), contract.UpdateProductQuantity{
        ProductID: "not-a-uuid",
        UserID:    uuid.NewString(),
        Quantity:  50,
    })

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceUpdateProductQuantity_WhenProductNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{}, 0, contract.ErrProductNotFound)

    err = service.UpdateProductQuantity(context.Background(), contract.UpdateProductQuantity{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Quantity:  50,
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceUpdateProductQuantity_WhenValidParams_ThenRepositoryUpdateQuantityCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().UpdateQuantity(gomock.Any(), productID, uint64(50), 1).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductQuantityChanged, gomock.Any()).Return(nil)

    err = service.UpdateProductQuantity(context.Background(), contract.UpdateProductQuantity{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Quantity:  50,
    })

    require.NoError(t, err)
}

func TestServiceBlockProduct_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.BlockProduct(context.Background(), contract.BlockProduct{
        ProductID:   "not-a-uuid",
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceBlockProduct_WhenProductNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{}, 0, contract.ErrProductNotFound)

    err = service.BlockProduct(context.Background(), contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceBlockProduct_WhenValidParams_ThenRepositoryBlockCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().Block(gomock.Any(), productID, 1).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductBlocked, gomock.Any()).Return(nil)

    err = service.BlockProduct(context.Background(), contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.NoError(t, err)
}

func TestServiceUnblockProduct_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.UnblockProduct(context.Background(), contract.UnblockProduct{
        ProductID:   "not-a-uuid",
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceUnblockProduct_WhenProductNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{}, 0, contract.ErrProductNotFound)

    err = service.UnblockProduct(context.Background(), contract.UnblockProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceUnblockProduct_WhenValidParams_ThenRepositoryUnblockCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusBlocked,
    }, 1, nil)
    repository.EXPECT().Unblock(gomock.Any(), productID, 1).Return(nil)

    err = service.UnblockProduct(context.Background(), contract.UnblockProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.NoError(t, err)
}

func TestServiceSearchProducts_ThenRepositorySearchByNameCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().SearchByName(gomock.Any(), "UniqueSearch").Return([]contract.Product{
        {ID: productID, Name: "UniqueSearchName", Status: contract.ProductStatusPending},
    }, nil)

    productsList, err := service.SearchProducts(context.Background(), contract.SearchProducts{Query: "UniqueSearch"})

    require.NoError(t, err)
    require.Len(t, productsList, 1)
    require.Equal(t, productID, productsList[0].ID)
    require.Equal(t, "UniqueSearchName", productsList[0].Name)
}

func TestServiceListProducts_WhenCategoryFilter_ThenRepositoryListByCategoryCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().ListByCategory(gomock.Any(), "Drinks").Return([]contract.Product{
        {ID: productID, Name: "CategoryFilter", Status: contract.ProductStatusPending, Category: "Drinks"},
    }, nil)

    productsList, err := service.ListProducts(context.Background(), contract.ListProducts{Category: "Drinks"})

    require.NoError(t, err)
    require.Len(t, productsList, 1)
    require.Equal(t, productID, productsList[0].ID)
    require.Equal(t, "Drinks", productsList[0].Category)
}

func TestServiceListProducts_WhenPriceRange_ThenRepositoryListByPriceRangeCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().ListByPriceRange(gomock.Any(), uint64(1000), uint64(3000)).Return([]contract.Product{
        {ID: productID, Name: "Mid", Status: contract.ProductStatusPending, Price: 2000},
    }, nil)

    productsList, err := service.ListProducts(context.Background(), contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})

    require.NoError(t, err)
    require.Len(t, productsList, 1)
    require.Equal(t, productID, productsList[0].ID)
    require.Equal(t, uint64(2000), productsList[0].Price)
}

func TestServiceListProducts_WhenSortByPrice_ThenRepositoryListByPriceSortCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    lowID := uuid.NewString()
    highID := uuid.NewString()

    repository.EXPECT().ListByPriceSort(gomock.Any(), "asc").Return([]contract.Product{
        {ID: lowID, Name: "LowPrice", Status: contract.ProductStatusPending, Price: 100},
        {ID: highID, Name: "HighPrice", Status: contract.ProductStatusPending, Price: 9999},
    }, nil)

    productsList, err := service.ListProducts(context.Background(), contract.ListProducts{SortBy: "price", SortOrder: "asc"})

    require.NoError(t, err)
    require.Len(t, productsList, 2)
    require.Equal(t, lowID, productsList[0].ID)
    require.Equal(t, highID, productsList[1].ID)
}

func TestServiceListProducts_WhenSortByCreatedAt_ThenRepositoryListByCreatedAtSortCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    oldID := uuid.NewString()
    newID := uuid.NewString()

    repository.EXPECT().ListByCreatedAtSort(gomock.Any(), "desc").Return([]contract.Product{
        {ID: newID, Name: "NewProduct", Status: contract.ProductStatusPending},
        {ID: oldID, Name: "OldProduct", Status: contract.ProductStatusPending},
    }, nil)

    productsList, err := service.ListProducts(context.Background(), contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})

    require.NoError(t, err)
    require.Len(t, productsList, 2)
    require.Equal(t, newID, productsList[0].ID)
    require.Equal(t, oldID, productsList[1].ID)
}

func TestServiceModerationStatistics_ThenRepositoryModerationStatisticsCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    repository.EXPECT().ModerationStatistics(gomock.Any(), "2024-01-01", "2030-12-31").Return(contract.ModerationStats{
        PeriodStart:   "2024-01-01",
        PeriodEnd:     "2030-12-31",
        TotalCreated:  2,
        TotalApproved: 1,
        TotalRejected: 1,
    }, nil)

    stats, err := service.ModerationStatistics(context.Background(), contract.ModerationStatistics{
        DateFrom: "2024-01-01",
        DateTo:   "2030-12-31",
    })

    require.NoError(t, err)
    require.Equal(t, uint64(2), stats.TotalCreated)
    require.Equal(t, uint64(1), stats.TotalApproved)
    require.Equal(t, uint64(1), stats.TotalRejected)
}

func TestServiceCreateProduct_WhenRequirePriceAndZeroPrice_ThenErrProductPriceRequired(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID:            uuid.NewString(),
        UserID:               uuid.NewString(),
        Name:                 "NoPrice",
        RequirePriceQuantity: true,
        Price:                0,
        Quantity:             100,
    })

    require.ErrorIs(t, err, contract.ErrProductPriceRequired)
}

func TestServiceCreateProduct_WhenRequirePriceAndZeroQuantity_ThenErrProductQuantityRequired(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID:            uuid.NewString(),
        UserID:               uuid.NewString(),
        Name:                 "NoQuantity",
        RequirePriceQuantity: true,
        Price:                100,
        Quantity:             0,
    })

    require.ErrorIs(t, err, contract.ErrProductQuantityRequired)
}

func TestServiceCreateProduct_WhenNameTooLong_ThenErrProductNameTooLong(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: uuid.NewString(),
        UserID:    uuid.NewString(),
        Name:      "A" + string(make([]byte, 200)),
    })

    require.ErrorIs(t, err, contract.ErrProductNameTooLong)
}

func TestServiceUpdateProduct_WhenNameTooLong_ThenErrProductNameTooLong(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
        ProductID: uuid.NewString(),
        UserID:    uuid.NewString(),
        Name:      "A" + string(make([]byte, 200)),
    })

    require.ErrorIs(t, err, contract.ErrProductNameTooLong)
}

func TestServiceCreateProduct_WhenDescriptionProvided_ThenRepositoryCreateWithDescription(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Create(gomock.Any(), productID, gomock.Any(), "Described", "", "Fresh coffee", "", uint64(0), uint64(0), 1,
        contract.ProductStatusPending, contract.ProductApproveReason(""), contract.ProductRejectionReason("")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductCreated, gomock.Any()).Return(nil)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID:   productID,
        UserID:      uuid.NewString(),
        Name:        "Described",
        Description: "Fresh coffee",
    })

    require.NoError(t, err)
}

func TestServiceUpdateProduct_WhenExtendedFields_ThenRepositoryUpdateNameWithFields(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()
    newCategory := "Food"
    newPrice := uint64(2500)

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().UpdateName(gomock.Any(), productID, "Updated", 1,
        contract.ProductStatusPending, &newCategory, &newPrice, nil, nil).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductUpdated, gomock.Any()).Return(nil)

    err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
        ProductID:   productID,
        UserID:      uuid.NewString(),
        Name:        "Updated",
        NewCategory: &newCategory,
        NewPrice:    &newPrice,
    })

    require.NoError(t, err)
}

func TestServiceUpdateProductPrice_WhenPriceExceedsMax_ThenErrProductPriceExceeded(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
        ProductID: uuid.NewString(),
        UserID:    uuid.NewString(),
        Price:     10_000_001,
    })

    require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
}

func TestServiceCreateProduct_WhenPriceExceedsMax_ThenErrProductPriceExceeded(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: uuid.NewString(),
        UserID:    uuid.NewString(),
        Name:      "TooExpensive",
        Price:     10_000_001,
    })

    require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
}

func TestServiceApproveProduct_WhenSelfModeration_ThenErrSelfModeration(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()
    ownerID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        UserID: ownerID,
        Status: contract.ProductStatusPending,
    }, 1, nil)

    err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: ownerID,
    })

    require.ErrorIs(t, err, contract.ErrSelfModeration)
}

func TestServiceRejectProduct_WhenSelfModeration_ThenErrSelfModeration(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()
    ownerID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        UserID: ownerID,
        Status: contract.ProductStatusPending,
    }, 1, nil)

    err = service.RejectProduct(context.Background(), contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: ownerID,
    })

    require.ErrorIs(t, err, contract.ErrSelfModeration)
}

func TestServiceRejectProduct_WhenReasonTooShort_ThenErrRejectReasonTooShort(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().RejectionCount(gomock.Any(), productID).Return(0, nil)

    err = service.RejectProduct(context.Background(), contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      "Short",
    })

    require.ErrorIs(t, err, contract.ErrRejectReasonTooShort)
}

func TestServiceGetProduct_WhenIncludeTimestamps_ThenTimestampsKept(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:        productID,
        Name:      testhelper.TestProductName,
        Status:    contract.ProductStatusPending,
        CreatedAt: "2024-01-01 10:00:00",
        UpdatedAt: "2024-01-01 10:00:00",
    }, 1, nil)

    product, err := service.GetProduct(context.Background(), contract.GetProduct{
        ProductID:         productID,
        IncludeTimestamps: true,
    })

    require.NoError(t, err)
    require.NotEmpty(t, product.CreatedAt)
    require.NotEmpty(t, product.UpdatedAt)
}

func TestServicePendingProducts_WhenPagination_ThenRepositoryListByStatusPaginatedCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().ListByStatusPaginated(gomock.Any(), contract.ProductStatusPending, uint64(1), uint64(1)).Return([]contract.Product{
        {ID: productID, Name: "Pagination1", Status: contract.ProductStatusPending},
    }, nil)

    productsList, err := service.PendingProducts(context.Background(), contract.PendingProducts{Page: 1, Limit: 1})

    require.NoError(t, err)
    require.Len(t, productsList, 1)
    require.Equal(t, productID, productsList[0].ID)
}

func TestServiceListProducts_WhenCreatedRange_ThenRepositoryListByCreatedRangeCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    repository.EXPECT().ListByCreatedRange(gomock.Any(), "2099-01-01", "2099-12-31").Return([]contract.Product{}, nil)

    productsList, err := service.ListProducts(context.Background(), contract.ListProducts{
        CreatedFrom: "2099-01-01",
        CreatedTo:   "2099-12-31",
    })

    require.NoError(t, err)
    require.Empty(t, productsList)
}

func TestServiceSearchProducts_WhenSearchInDescription_ThenRepositorySearchInDescriptionCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().SearchInDescription(gomock.Any(), "unique").Return([]contract.Product{
        {ID: productID, Name: "SearchDesc", Status: contract.ProductStatusPending},
    }, nil)

    productsList, err := service.SearchProducts(context.Background(), contract.SearchProducts{
        Query:    "unique",
        SearchIn: "description",
    })

    require.NoError(t, err)
    require.Len(t, productsList, 1)
    require.Equal(t, productID, productsList[0].ID)
}

func TestServiceProductHistory_WhenEventTypeFilter_ThenRepositoryListEventsWithType(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().ListEvents(gomock.Any(), productID, contract.EventProductCreated, "", "").Return([]contract.ProductHistoryRow{
        {Event: contract.EventProductCreated, Name: testhelper.TestProductName},
    }, nil)

    history, err := service.ProductHistory(context.Background(), contract.ProductHistory{
        ProductID: productID,
        EventType: contract.EventProductCreated,
    })

    require.NoError(t, err)
    require.Len(t, history, 1)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
}

func TestServiceBlockProduct_WhenProductDeleted_ThenErrProductAlreadyDeleted(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusDeleted,
    }, 1, nil)

    err = service.BlockProduct(context.Background(), contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
}

func TestServiceDeleteProduct_WhenProductBlocked_ThenErrProductBlocked(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusBlocked,
    }, 1, nil)

    err = service.DeleteProduct(context.Background(), contract.DeleteProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductBlocked)
}

func TestServiceCreateProduct_WhenIdempotencyKey_ThenRepositoryCreateWithKey(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Create(gomock.Any(), productID, gomock.Any(), "Idempotent", "", "", "key-42",
        uint64(0), uint64(0), 1, contract.ProductStatusPending, contract.ProductApproveReason(""), contract.ProductRejectionReason("")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductCreated, gomock.Any()).Return(nil)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID:      productID,
        UserID:         uuid.NewString(),
        Name:           "Idempotent",
        IdempotencyKey: "key-42",
    })

    require.NoError(t, err)
}

func TestServiceCreateProduct_WhenCatHighPrice_ThenNotAutoApproved(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Create(gomock.Any(), productID, gomock.Any(), "Кот", "", "", "",
        uint64(6000), uint64(0), 1, contract.ProductStatusPending, contract.ProductApproveReason(""), contract.ProductRejectionReason("")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductCreated, gomock.Any()).Return(nil)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      "Кот",
        Price:     6000,
    })

    require.NoError(t, err)
}

func TestServiceCreateProduct_WhenCatPrice5000_ThenAutoApproved(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Create(gomock.Any(), productID, gomock.Any(), "Кот", "", "", "",
        uint64(5000), uint64(0), 1, contract.ProductStatusApproved, contract.ProductApproveReasonAuto, contract.ProductRejectionReason("")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductCreated, gomock.Any()).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductAutoApproved, gomock.Any()).Return(nil)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      "Кот",
        Price:     5000,
    })

    require.NoError(t, err)
}

func TestServiceRejectProduct_WhenRepeatedRejectionShortReason_ThenErrSecondRejectReasonTooShort(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().RejectionCount(gomock.Any(), productID).Return(1, nil)

    err = service.RejectProduct(context.Background(), contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      "Второе отклонение коротко",
    })

    require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
}

func TestServiceRejectProduct_WhenRepeatedRejectionLongReason_ThenRepositoryRejectCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()
    longReason := "Причина отклонения должна содержать не менее пятидесяти символов."

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().RejectionCount(gomock.Any(), productID).Return(1, nil)
    repository.EXPECT().Reject(gomock.Any(), productID, 1,
        contract.ProductRejectionReason(longReason)).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductRejected, gomock.Any()).Return(nil)

    err = service.RejectProduct(context.Background(), contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      longReason,
    })

    require.NoError(t, err)
}

func TestServiceUpdateProductPrice_WhenChangeOver30Percent_ThenResetModeration(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Price:  1000,
        Status: contract.ProductStatusApproved,
    }, 1, nil)
    repository.EXPECT().UpdatePrice(gomock.Any(), productID, uint64(1310), 1, true).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductPriceChanged, gomock.Any()).Return(nil)

    err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Price:     1310,
    })

    require.NoError(t, err)
}

func TestServiceUpdateProductPrice_WhenChangeExactly30Percent_ThenNoReset(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Price:  1000,
        Status: contract.ProductStatusApproved,
    }, 1, nil)
    repository.EXPECT().UpdatePrice(gomock.Any(), productID, uint64(1300), 1, false).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductPriceChanged, gomock.Any()).Return(nil)

    err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Price:     1300,
    })

    require.NoError(t, err)
}

func TestServiceCreateProduct_WhenFraudKeywordInDescription_ThenAutoRejected(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Create(gomock.Any(), productID, gomock.Any(), "FreeKeyword", "", "Получите подарок бесплатно", "",
        uint64(0), uint64(0), 1, contract.ProductStatusRejected, contract.ProductApproveReason(""),
        contract.ProductRejectionReasonAuto).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductCreated, gomock.Any()).Return(nil)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID:   productID,
        UserID:      uuid.NewString(),
        Name:        "FreeKeyword",
        Description: "Получите подарок бесплатно",
    })

    require.NoError(t, err)
}

func TestServiceApproveProduct_WhenAutoRejected_ThenErrProductCannotBeApproved(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:              productID,
        Name:            testhelper.TestProductName,
        Status:          contract.ProductStatusRejected,
        RejectionReason: contract.ProductRejectionReasonAuto,
    }, 1, nil)

    err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
}

func TestServiceUpdateProduct_WhenNewDescriptionHasFraudKeyword_ThenAutoRejected(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()
    fraudulentDescription := "Обновлённое описание: бесплатно"
    auto := contract.ProductRejectionReasonAuto

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   "UpdateToFreeKeyword",
        Status: contract.ProductStatusApproved,
    }, 1, nil)
    repository.EXPECT().UpdateName(gomock.Any(), productID, "UpdateToFreeKeyword", 1,
        contract.ProductStatusRejected, nil, nil, &fraudulentDescription, &auto).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductUpdated, gomock.Any()).Return(nil)

    err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
        ProductID:      productID,
        UserID:         uuid.NewString(),
        Name:           "UpdateToFreeKeyword",
        NewDescription: &fraudulentDescription,
    })

    require.NoError(t, err)
}

func TestServiceRestoreProduct_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.RestoreProduct(context.Background(), contract.RestoreProduct{
        ProductID: "not-a-uuid",
        UserID:    uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceRestoreProduct_WhenProductNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{}, 0, contract.ErrProductNotFound)

    err = service.RestoreProduct(context.Background(), contract.RestoreProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceRestoreProduct_WhenValidParams_ThenRepositoryRestoreCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusDeleted,
    }, 1, nil)
    repository.EXPECT().Restore(gomock.Any(), productID, 1).Return(nil)

    err = service.RestoreProduct(context.Background(), contract.RestoreProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
    })

    require.NoError(t, err)
}

func TestServiceDeleteProduct_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.DeleteProduct(context.Background(), contract.DeleteProduct{
        ProductID: "not-a-uuid",
        UserID:    uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceDeleteProduct_WhenProductNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{}, 0, contract.ErrProductNotFound)

    err = service.DeleteProduct(context.Background(), contract.DeleteProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceDeleteProduct_WhenAlreadyDeleted_ThenErrProductAlreadyDeleted(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusDeleted,
    }, 1, nil)

    err = service.DeleteProduct(context.Background(), contract.DeleteProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
}

func TestServiceDeleteProduct_WhenValidParams_ThenRepositoryDeleteCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().Delete(gomock.Any(), productID, 1).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductDeleted, gomock.Any()).Return(nil)

    err = service.DeleteProduct(context.Background(), contract.DeleteProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
    })

    require.NoError(t, err)
}

func TestServiceApproveProduct_WhenCustomReason_ThenRepositoryApproveWithReason(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().Approve(gomock.Any(), productID, 1,
        contract.ProductApproveReason("All looks good")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductApproved, gomock.Any()).Return(nil)

    err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      "All looks good",
    })

    require.NoError(t, err)
}

func TestServiceRejectProduct_WhenCustomReason_ThenRepositoryRejectWithReason(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().RejectionCount(gomock.Any(), productID).Return(0, nil)
    repository.EXPECT().Reject(gomock.Any(), productID, 1,
        contract.ProductRejectionReason("Wrong category")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductRejected, gomock.Any()).Return(nil)

    err = service.RejectProduct(context.Background(), contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      "Wrong category",
    })

    require.NoError(t, err)
}

func TestServiceCreateProduct_WhenNameHasExtraSpaces_ThenRepositoryCreateWithNormalizedName(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Create(gomock.Any(), productID, gomock.Any(), "Coffee", "", "", "", uint64(0), uint64(0), 1,
        contract.ProductStatusPending, contract.ProductApproveReason(""), contract.ProductRejectionReason("")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductCreated, gomock.Any()).Return(nil)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      "  Coffee  ",
    })

    require.NoError(t, err)
}

func TestServiceUpdateProduct_WhenNameHasExtraSpaces_ThenRepositoryUpdateNameWithNormalizedName(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   "Coffee",
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().UpdateName(gomock.Any(), productID, "Green Tea", 1,
        contract.ProductStatusPending, nil, nil, nil, nil).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductUpdated, gomock.Any()).Return(nil)

    err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      "  Green   Tea  ",
    })

    require.NoError(t, err)
}

func TestServicePendingProducts_ThenRepositoryListByStatusCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().ListByStatus(gomock.Any(), contract.ProductStatusPending).Return([]contract.Product{
        {ID: productID, Name: "Pending", Status: contract.ProductStatusPending},
    }, nil)

    productsList, err := service.PendingProducts(context.Background(), contract.PendingProducts{})

    require.NoError(t, err)
    require.Len(t, productsList, 1)
    require.Equal(t, productID, productsList[0].ID)
    require.Equal(t, contract.ProductStatusPending, productsList[0].Status)
}

func TestServiceCreateProduct_WhenAutoApproveName_ThenRepositoryCreateApprovedAndAutoEvent(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    repository.EXPECT().Create(gomock.Any(), productID, userID, "Кот", "", "", "", uint64(0), uint64(0), 1,
        contract.ProductStatusApproved, contract.ProductApproveReasonAuto, contract.ProductRejectionReason("")).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductCreated, gomock.Any()).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductAutoApproved, gomock.Any()).Return(nil)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Кот",
    })

    require.NoError(t, err)
}

func TestServiceProductHistory_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    _, err = service.ProductHistory(context.Background(), contract.ProductHistory{ProductID: "not-a-uuid"})

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceProductHistory_WhenValidParams_ThenRepositoryListEventsCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().ListEvents(gomock.Any(), productID, contract.ProductEvent(""), "", "").Return([]contract.ProductHistoryRow{
        {Event: contract.EventProductCreated, Name: "Кот"},
        {Event: contract.EventProductAutoApproved, Name: "Кот", ApproveReason: contract.ProductApproveReasonAuto},
    }, nil)

    history, err := service.ProductHistory(context.Background(), contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.Len(t, history, 2)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
    require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
    require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
}

func TestServiceRejectProduct_WhenInvalidProductID_ThenErrInvalidProductID(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    err = service.RejectProduct(context.Background(), contract.RejectProduct{
        ProductID:   "not-a-uuid",
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestServiceRejectProduct_WhenProductNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{}, 0, contract.ErrProductNotFound)

    err = service.RejectProduct(context.Background(), contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceRejectProduct_WhenValidParams_ThenRepositoryRejectCalled(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    productID := uuid.NewString()

    repository.EXPECT().Get(gomock.Any(), productID).Return(contract.Product{
        ID:     productID,
        Name:   testhelper.TestProductName,
        Status: contract.ProductStatusPending,
    }, 1, nil)
    repository.EXPECT().Reject(gomock.Any(), productID, 1, contract.ProductRejectionReasonModerator).Return(nil)
    repository.EXPECT().SaveEvent(gomock.Any(), productID, contract.EventProductRejected, gomock.Any()).Return(nil)

    err = service.RejectProduct(context.Background(), contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.NoError(t, err)
}

func TestServiceCreateProduct_WhenRepositoryError_ThenPropagated(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
        Return(contract.ErrProductAlreadyExists)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: uuid.NewString(),
        UserID:    uuid.NewString(),
        Name:      testhelper.TestProductName,
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}
