package adminpayments

import "errors"

var (
	ErrNotFound          = errors.New("payment record not found")
	ErrInvalidPagination = errors.New("invalid pagination")
	ErrInvalidFilter     = errors.New("invalid filter")
)
