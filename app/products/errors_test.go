package products_test

import (
	"errors"
	"testing"

	"architecture-bricks/app/products"
	"architecture-bricks/app/products/domain"
	"architecture-bricks/contract"

	"github.com/stretchr/testify/require"
)

func TestErrorMapper(t *testing.T) {
	t.Parallel()

	mapper := products.ErrorMapper{}
	unknownErr := errors.New("unknown")

	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "when_already_exists_then_contract", err: domain.ErrProductAlreadyExists, want: contract.ErrProductAlreadyExists},
		{name: "when_invalid_product_id_then_contract", err: domain.ErrInvalidProductID, want: contract.ErrInvalidProductID},
		{name: "when_invalid_user_id_then_contract", err: domain.ErrInvalidUserID, want: contract.ErrInvalidUserID},
		{name: "when_name_required_then_contract", err: domain.ErrProductNameRequired, want: contract.ErrProductNameRequired},
		{name: "when_already_approved_then_contract", err: domain.ErrProductAlreadyApproved, want: contract.ErrProductAlreadyApproved},
		{name: "when_already_rejected_then_contract", err: domain.ErrProductAlreadyRejected, want: contract.ErrProductAlreadyRejected},
		{name: "when_already_deleted_then_contract", err: domain.ErrProductAlreadyDeleted, want: contract.ErrProductAlreadyDeleted},
		{name: "when_price_required_then_contract", err: domain.ErrProductPriceRequired, want: contract.ErrProductPriceRequired},
		{name: "when_quantity_required_then_contract", err: domain.ErrProductQuantityRequired, want: contract.ErrProductQuantityRequired},
		{name: "when_name_too_long_then_contract", err: domain.ErrProductNameTooLong, want: contract.ErrProductNameTooLong},
		{name: "when_price_exceeded_then_contract", err: domain.ErrProductPriceExceeded, want: contract.ErrProductPriceExceeded},
		{name: "when_self_moderation_then_contract", err: domain.ErrSelfModeration, want: contract.ErrSelfModeration},
		{name: "when_reject_reason_required_then_contract", err: domain.ErrRejectReasonRequired, want: contract.ErrRejectReasonRequired},
		{name: "when_reject_reason_too_short_then_contract", err: domain.ErrRejectReasonTooShort, want: contract.ErrRejectReasonTooShort},
		{name: "when_second_reject_reason_too_short_then_contract", err: domain.ErrSecondRejectReasonTooShort, want: contract.ErrSecondRejectReasonTooShort},
		{name: "when_product_blocked_then_contract", err: domain.ErrProductBlocked, want: contract.ErrProductBlocked},
		{name: "when_cannot_be_approved_then_contract", err: domain.ErrProductCannotBeApproved, want: contract.ErrProductCannotBeApproved},
		{name: "when_unknown_error_then_returned", err: unknownErr, want: unknownErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := mapper.Map(tt.err)

			require.ErrorIs(t, got, tt.want)
		})
	}
}
