package products_test

import (
	"errors"
	"testing"

	"architecture-bricks/app/products"
	"architecture-bricks/app/products/domain"
	"architecture-bricks/contract"

	"github.com/stretchr/testify/require"
)

func TestMapper_Map_when_domain_errors_then_contract_errors(t *testing.T) {
	t.Parallel()

	mapper := products.NewMapper()

	require.Equal(t, contract.ErrInvalidProductID, mapper.Map(domain.ErrInvalidProductID))
	require.Equal(t, contract.ErrInvalidUserID, mapper.Map(domain.ErrInvalidUserID))
	require.Equal(t, contract.ErrProductNameRequired, mapper.Map(domain.ErrProductNameRequired))
	require.Equal(t, contract.ErrProductAlreadyExists, mapper.Map(domain.ErrProductAlreadyExists))
	require.Equal(t, contract.ErrProductNotFound, mapper.Map(domain.ErrProductNotFound))
	require.Equal(t, contract.ErrProductNameNotChanged, mapper.Map(domain.ErrProductNameNotChanged))
	require.Equal(t, contract.ErrProductAlreadyChanged, mapper.Map(domain.ErrProductAlreadyChanged))
	require.Equal(t, contract.ErrProductAlreadyApproved, mapper.Map(domain.ErrProductAlreadyApproved))
	require.Equal(t, contract.ErrProductAlreadyRejected, mapper.Map(domain.ErrProductAlreadyRejected))
	require.Equal(t, contract.ErrProductAlreadyDeleted, mapper.Map(domain.ErrProductAlreadyDeleted))
	require.Equal(t, contract.ErrProductPriceRequired, mapper.Map(domain.ErrProductPriceRequired))
	require.Equal(t, contract.ErrProductQuantityRequired, mapper.Map(domain.ErrProductQuantityRequired))
	require.Equal(t, contract.ErrProductNameTooLong, mapper.Map(domain.ErrProductNameTooLong))
	require.Equal(t, contract.ErrProductNameInvalidChars, mapper.Map(domain.ErrProductNameInvalidChars))
	require.Equal(t, contract.ErrProductPriceExceeded, mapper.Map(domain.ErrProductPriceExceeded))
	require.Equal(t, contract.ErrSelfModeration, mapper.Map(domain.ErrSelfModeration))
	require.Equal(t, contract.ErrRejectReasonTooShort, mapper.Map(domain.ErrRejectReasonTooShort))
	require.Equal(t, contract.ErrSecondRejectReasonTooShort, mapper.Map(domain.ErrSecondRejectReasonTooShort))
	require.Equal(t, contract.ErrProductBlocked, mapper.Map(domain.ErrProductBlocked))
	require.Equal(t, contract.ErrProductCannotBeApproved, mapper.Map(domain.ErrProductCannotBeApproved))
}

func TestMapper_Map_when_unknown_error_then_same_error(t *testing.T) {
	t.Parallel()

	mapper := products.NewMapper()
	someErr := errors.New("some error")

	require.Equal(t, someErr, mapper.Map(someErr))
}
