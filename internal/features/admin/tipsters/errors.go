package admintipsters

import "errors"

var ErrNotFound = errors.New("tipster profile not found")
var ErrUserNotFound = errors.New("user not found")
var ErrTipsterAlreadyExists = errors.New("tipster profile already exists for this user")
var ErrDisplayNameTaken = errors.New("tipster display name is already taken")
var ErrEmailNotVerified = errors.New("tipster email must be verified before activation")
var ErrUserSuspended = errors.New("user account is suspended")
var ErrInvalidPagination = errors.New("limit and offset must be non-negative integers")
var ErrNoAvailableEarnings = errors.New("tipster has no available earnings to payout")
var ErrPayoutNotFound = errors.New("payout not found")
var ErrPayoutNotPending = errors.New("payout is not pending")
