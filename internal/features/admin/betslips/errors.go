package adminbetslips

import "errors"

var ErrNotFound = errors.New("betslip not found")
var ErrLegNotFound = errors.New("betslip leg not found")
var ErrInvalidPagination = errors.New("limit and offset must be non-negative integers")
var ErrInvalidFilter = errors.New("one or more filter values are invalid")
