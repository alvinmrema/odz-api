package social

import "errors"

var ErrNotFound = errors.New("social resource not found")
var ErrInvalidPagination = errors.New("limit and offset must be non-negative integers")
var ErrInvalidFilter = errors.New("one or more filter values are invalid")
var ErrInvalidPostType = errors.New("post type is invalid")
var ErrInvalidPostStatus = errors.New("post status is invalid")
var ErrTipsterNotFound = errors.New("active tipster not found")
var ErrBetslipNotFound = errors.New("published betslip not found for tipster")
var ErrCommentParentNotFound = errors.New("parent comment not found for post")
var ErrCannotFollowSelf = errors.New("users cannot follow their own tipster profile")
var ErrAuthenticationRequired = errors.New("authentication is required")
