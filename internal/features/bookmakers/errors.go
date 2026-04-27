package bookmakers

import "errors"

var ErrInvalidPagination = errors.New("limit and offset must be non-negative integers")
