package users

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("user not found")
var ErrNoFieldsToUpdate = errors.New("at least one field must be provided")
var ErrUsernameTaken = errors.New("username is already taken")
var ErrEmailTaken = errors.New("email is already taken")
var ErrSuspendedUser = errors.New("user account is suspended")

type Store interface {
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	UpdateProfile(ctx context.Context, update ProfileUpdate) error
}
