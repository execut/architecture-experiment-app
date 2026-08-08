package domain

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrInvalidProductID      = errors.New("invalid product id")
	ErrInvalidUserID         = errors.New("invalid user id")
	ErrProductNameRequired   = errors.New("product name is required")
	ErrProductAlreadyExists  = errors.New("product already exists")
	ErrProductNotFound       = errors.New("product not found")
)

// Product — агрегат товара.
type Product struct {
	id      string
	userID  string
	name    string
	status  string
	version int
}

func NewProduct(id, userID, name string) (*Product, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrInvalidProductID
	}

	if _, err := uuid.Parse(userID); err != nil {
		return nil, ErrInvalidUserID
	}

	if strings.TrimSpace(name) == "" {
		return nil, ErrProductNameRequired
	}

	return &Product{
		id:      id,
		userID:  userID,
		name:    name,
		status:  "pending",
		version: 1,
	}, nil
}

func (p *Product) ID() string {
	return p.id
}

func (p *Product) UserID() string {
	return p.userID
}

func (p *Product) Name() string {
	return p.name
}

func (p *Product) Status() string {
	return p.status
}

func (p *Product) Version() int {
	return p.version
}

// RestoreProduct восстанавливает товар из сохранённого состояния.
func RestoreProduct(id, userID, name, status string, version int) (*Product, error) {
	return &Product{
		id:      id,
		userID:  userID,
		name:    name,
		status:  status,
		version: version,
	}, nil
}
