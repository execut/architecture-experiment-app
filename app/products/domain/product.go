package domain

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrInvalidProductID     = errors.New("invalid product id")
	ErrInvalidUserID        = errors.New("invalid user id")
	ErrProductNameRequired  = errors.New("product name is required")
	ErrProductAlreadyExists = errors.New("product already exists")
	ErrProductNotFound      = errors.New("product not found")
)

const (
	statusPending = "pending"

	initialVersion = 1
)

// Product — агрегат товара.
type Product struct {
	id      string
	userID  string
	name    string
	status  string
	version int
}

func NewProduct(id string, userID string, name string) (*Product, error) {
	if err := validateID(id); err != nil {
		return nil, ErrInvalidProductID
	}

	if err := validateID(userID); err != nil {
		return nil, ErrInvalidUserID
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrProductNameRequired
	}

	return &Product{
		id:      id,
		userID:  userID,
		name:    name,
		status:  statusPending,
		version: initialVersion,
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

// NewExistingProduct — восстановление агрегата из данных хранилища.
func NewExistingProduct(id string, userID string, name string, status string, version int) (*Product, error) {
	if err := validateID(id); err != nil {
		return nil, ErrInvalidProductID
	}

	if err := validateID(userID); err != nil {
		return nil, ErrInvalidUserID
	}

	return &Product{
		id:      id,
		userID:  userID,
		name:    name,
		status:  status,
		version: version,
	}, nil
}

func validateID(id string) error {
	_, err := uuid.Parse(id)

	return err
}
