package domain

import (
    "errors"

    "github.com/google/uuid"
)

var ErrInvalidUserID = errors.New("invalid user id")

// UserID — объект-значение идентификатора пользователя.
type UserID struct {
    value string
}

func NewUserID(value string) (UserID, error) {
    if _, err := uuid.Parse(value); err != nil {
        return UserID{}, ErrInvalidUserID
    }

    return UserID{value: value}, nil
}

func (id UserID) String() string {
    return id.value
}
