package domain

import "github.com/google/uuid"

type UserID struct {
    value uuid.UUID
}

func NewUserID(value string) (UserID, error) {
    parsed, err := uuid.Parse(value)
    if err != nil {
        return UserID{}, ErrInvalidUserID
    }

    return UserID{value: parsed}, nil
}

func (u UserID) Value() uuid.UUID {
    return u.value
}

func (u UserID) String() string {
    return u.value.String()
}
