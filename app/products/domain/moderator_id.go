package domain

import "github.com/google/uuid"

// ModeratorID — VO идентификатора модератора.
type ModeratorID struct {
    value string
}

func NewModeratorID(value string) (ModeratorID, error) {
    if _, err := uuid.Parse(value); err != nil {
        return ModeratorID{}, ErrInvalidModeratorID
    }

    return ModeratorID{value: value}, nil
}

func (id ModeratorID) String() string {
    return id.value
}
