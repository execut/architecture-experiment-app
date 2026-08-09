package domain

import (
	"encoding/json"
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

func (id UserID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.value)
}

func (id *UserID) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	if value == "" {
		return nil
	}

	userID, err := NewUserID(value)
	if err != nil {
		return err
	}

	id.value = userID.value

	return nil
}
