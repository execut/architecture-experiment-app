//go:generate mockgen -source=service.go -destination=tests_common/mocks/product_repository_mock.go -package=mocks ProductRepository

package products_test

import (
    "context"
    "testing"

    "architecture-bricks/app/products"
    "architecture-bricks/app/products/tests_common/mocks"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
    "go.uber.org/mock/gomock"
)

func TestCreateProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_valid_params_then_product_created", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), products.Product{
            ID:      productID,
            UserID:  userID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }).Return(nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      testProductName,
        })

        require.NoError(t, err)
    })

    t.Run("when_invalid_product_id_then_err_invalid_product_id", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: "not-a-uuid",
            UserID:    uuid.NewString(),
            Name:      testProductName,
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_invalid_user_id_then_err_invalid_user_id", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    "not-a-uuid",
            Name:      testProductName,
        })

        require.ErrorIs(t, err, contract.ErrInvalidUserID)
    })

    t.Run("when_empty_name_then_err_product_name_required", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      "",
        })

        require.ErrorIs(t, err, contract.ErrProductNameRequired)
    })

    t.Run("when_repository_returns_already_exists_then_err_product_already_exists", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any()).Return(contract.ErrProductAlreadyExists)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      testProductName,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
    })
}

func TestGetProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_product_found_then_parameters_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:     productID,
            UserID: userID,
            Name:   testProductName,
            Status: contract.ProductStatusPending,
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        product, err := service.GetProduct(context.Background(), contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            UserID: userID,
            Name:   testProductName,
            Status: contract.ProductStatusPending,
        }, product)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{}, contract.ErrProductNotFound)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        _, err = service.GetProduct(context.Background(), contract.GetProduct{ProductID: productID})

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}
