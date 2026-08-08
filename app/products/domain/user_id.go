package domain

import (
	"errors"

	"github.com/google/uuid"
)

var ErrInvalidUserID = errors.New("invalid user id")

// UserID — VO идентификатора пользователя.
type UserID struct {
	value string
}

func NewUserID(value string) (UserID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return UserID{}, ErrInvalidUserID
	}

	return UserID{value: id.String()}, nil
}

func (id UserID) String() string {
	return id.value
}
