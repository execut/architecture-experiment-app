package domain

import (
    "encoding/json"
    "errors"

    "github.com/google/uuid"
)

var ErrInvalidUserID = errors.New("invalid user id")

type UserID struct {
    value string
}

func NewUserID(value string) (UserID, error) {
    if _, err := uuid.Parse(value); err != nil {
        return UserID{}, ErrInvalidUserID
    }

    return UserID{value: value}, nil
}

func (u UserID) String() string {
    return u.value
}

func (u UserID) MarshalJSON() ([]byte, error) {
    return json.Marshal(u.value)
}
