package domain

import (
    "errors"
    "strings"
)

var (
    ErrProductNameRequired = errors.New("product name is required")
    ErrProductAlreadyExists = errors.New("product already exists")
)

// Product — агрегат товара. Корень агрегата для всех операций с товаром.
type Product struct {
    id      ProductID
    userID  UserID
    name    string
    version int
}

func NewProduct(id ProductID, userID UserID, name string) (*Product, error) {
    if strings.TrimSpace(name) == "" {
        return nil, ErrProductNameRequired
    }

    return &Product{
        id:      id,
        userID:  userID,
        name:    name,
        version: 0,
    }, nil
}

func (p *Product) ID() ProductID {
    return p.id
}

func (p *Product) UserID() UserID {
    return p.userID
}

func (p *Product) Name() string {
    return p.name
}

func (p *Product) Version() int {
    return p.version
}
