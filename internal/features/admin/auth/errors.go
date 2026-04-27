package adminauth

import "errors"

var ErrNotFound = errors.New("admin resource not found")
var ErrInvalidCredentials = errors.New("invalid admin credentials")
var ErrAdminSuspended = errors.New("admin account is suspended")
var ErrAdminLocked = errors.New("admin account is locked")
var ErrInvalidLoginCode = errors.New("invalid admin login code")
var ErrExpiredLoginCode = errors.New("admin login code has expired")
var ErrConsumedLoginCode = errors.New("admin login code has already been used")
var ErrLoginAttemptsExceeded = errors.New("admin login code attempt limit exceeded")
var ErrInvalidRefreshToken = errors.New("invalid admin refresh token")
var ErrExpiredSession = errors.New("admin session has expired")
var ErrInvalidAccessToken = errors.New("invalid admin access token")
