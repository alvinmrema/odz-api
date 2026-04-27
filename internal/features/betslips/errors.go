package betslips

import "errors"

var ErrNotFound = errors.New("betslip not found")
var ErrLegNotFound = errors.New("betslip leg not found")
var ErrBookmakerNotFound = errors.New("bookmaker not found")
var ErrInactiveBookmaker = errors.New("bookmaker is not active")
var ErrNoFieldsToUpdate = errors.New("at least one betslip field must be provided")
var ErrNoLegFieldsToUpdate = errors.New("at least one betslip leg field must be provided")
var ErrNotDraft = errors.New("only draft betslips can be modified")
var ErrCannotPublishWithoutLegs = errors.New("betslip must have at least one leg before publishing")
var ErrCannotPublishExpired = errors.New("cannot publish an expired betslip")
var ErrLegPositionTaken = errors.New("betslip leg position is already taken")
var ErrInvalidTimeFormat = errors.New("time values must use RFC3339 format")
var ErrInvalidFilter = errors.New("one or more filter values are invalid")
var ErrInvalidPagination = errors.New("limit and offset must be non-negative integers")
