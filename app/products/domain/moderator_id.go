package domain

import (
    "encoding/json"
    "errors"

    "github.com/google/uuid"
)

var ErrInvalidModeratorID = errors.New("invalid moderator id")

type ModeratorID struct {
    value string
}

func NewModeratorID(value string) (ModeratorID, error) {
    if _, err := uuid.Parse(value); err != nil {
        return ModeratorID{}, ErrInvalidModeratorID
    }

    return ModeratorID{value: value}, nil
}

func (m ModeratorID) String() string {
    return m.value
}

func (m ModeratorID) MarshalJSON() ([]byte, error) {
    return json.Marshal(m.value)
}
