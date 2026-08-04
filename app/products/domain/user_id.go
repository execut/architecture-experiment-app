package domain

import "github.com/google/uuid"

// UserID — VO идентификатора пользователя.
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
