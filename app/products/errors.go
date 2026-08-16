package products

import (
    "errors"

    "architecture-bricks/app/products/domain"
    "architecture-bricks/contract"
)

// Mapper переводит ошибки domain в ошибки contract.
type Mapper struct{}

func (m Mapper) Map(err error) error {
    switch {
    case errors.Is(err, domain.ErrInvalidProductID):
        return contract.ErrInvalidProductID
    case errors.Is(err, domain.ErrInvalidUserID):
        return contract.ErrInvalidUserID
    case errors.Is(err, domain.ErrProductNameRequired):
        return contract.ErrProductNameRequired
    case errors.Is(err, domain.ErrProductAlreadyExists):
        return contract.ErrProductAlreadyExists
    case errors.Is(err, domain.ErrProductNotFound):
        return contract.ErrProductNotFound
    default:
        return err
    }
}
