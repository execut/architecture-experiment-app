package domain

import (
    "github.com/google/uuid"
)

type ProductStatus string

const (
    ProductStatusPending  ProductStatus = "pending"
    ProductStatusApproved ProductStatus = "approved"
)

type ProductApproveReason string

const (
    ProductApproveReasonModerator ProductApproveReason = "Moderator"
)

type Product struct {
    ID            string
    UserID        string
    Name          string
    Status        ProductStatus
    ApproveReason ProductApproveReason
    Version       int
}

func NewProduct(id string, userID string, name string) (*Product, error) {
    if err := uuid.Validate(id); err != nil {
        return nil, ErrInvalidProductID
    }

    if err := uuid.Validate(userID); err != nil {
        return nil, ErrInvalidUserID
    }

    if name == "" {
        return nil, ErrProductNameRequired
    }

    return &Product{
        ID:      id,
        UserID:  userID,
        Name:    name,
        Status:  ProductStatusPending,
        Version: 1,
    }, nil
}

func (p *Product) UpdateName(name string) error {
    if name == "" {
        return ErrProductNameRequired
    }

    if name == p.Name {
        return ErrProductNameNotChanged
    }

    p.Name = name
    p.Version++

    return nil
}

func (p *Product) Approve() error {
    p.Status = ProductStatusApproved
    p.ApproveReason = ProductApproveReasonModerator
    p.Version++

    return nil
}
