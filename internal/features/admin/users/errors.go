package adminusers

import "errors"

var ErrNotFound = errors.New("user not found")
var ErrNoFieldsToUpdate = errors.New("at least one user field must be provided")
var ErrUsernameTaken = errors.New("username is already taken")
var ErrEmailTaken = errors.New("email is already taken")
var ErrPhoneTaken = errors.New("phone number is already taken")
var ErrInvalidPagination = errors.New("limit and offset must be non-negative integers")
