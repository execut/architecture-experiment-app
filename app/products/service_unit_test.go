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

    repository.EXPECT().Create(gomock.Any(), productID, userID, testhelper.TestProductName, 1).Return(nil)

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
    }, nil)

    product, err := service.GetProduct(context.Background(), contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, productID, product.ID)
    require.Equal(t, testhelper.TestProductName, product.Name)
    require.Equal(t, contract.ProductStatusPending, product.Status)
}

func TestServiceCreateProduct_WhenRepositoryError_ThenPropagated(t *testing.T) {
    t.Parallel()

    ctrl := gomock.NewController(t)
    repository := mocks.NewMockProductRepository(ctrl)

    service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
    require.NoError(t, err)

    repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
        Return(contract.ErrProductAlreadyExists)

    err = service.CreateProduct(context.Background(), contract.CreateProduct{
        ProductID: uuid.NewString(),
        UserID:    uuid.NewString(),
        Name:      testhelper.TestProductName,
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}
