package tipsters

import "errors"

var ErrNotFound = errors.New("tipster profile not found")
var ErrInactiveTipster = errors.New("tipster profile is not active")
var ErrEmailNotVerified = errors.New("tipster email must be verified")
var ErrNoFieldsToUpdate = errors.New("at least one tipster profile field must be provided")
var ErrDisplayNameTaken = errors.New("tipster display name is already taken")
var ErrInvalidPagination = errors.New("invalid pagination value")
var ErrInvalidFilter = errors.New("invalid filter value")
