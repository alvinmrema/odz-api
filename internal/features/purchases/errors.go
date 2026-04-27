package purchases

import "errors"

var ErrNotFound = errors.New("purchase request not found")
var ErrBetslipNotAvailable = errors.New("betslip is not available for purchase")
var ErrBetslipExpired = errors.New("expired betslips cannot be purchased")
var ErrAlreadyPurchased = errors.New("betslip has already been purchased")
var ErrInvalidPagination = errors.New("limit and offset must be non-negative integers")
var ErrInvalidFilter = errors.New("one or more filter values are invalid")
var ErrSuspendedUser = errors.New("user account is suspended")
var ErrInvalidWebhookSignature = errors.New("invalid payment webhook signature")
var ErrInvalidWebhookPayload = errors.New("invalid payment webhook payload")
