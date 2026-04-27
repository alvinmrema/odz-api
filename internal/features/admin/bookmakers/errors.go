package adminbookmakers

import "errors"

var ErrNotFound = errors.New("bookmaker not found")
var ErrNoFieldsToUpdate = errors.New("at least one bookmaker field must be provided")
var ErrNameTaken = errors.New("bookmaker name is already taken")
var ErrCodeTaken = errors.New("bookmaker code is already taken")
var ErrInvalidPagination = errors.New("limit and offset must be non-negative integers")
