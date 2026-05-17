package user

import (
	"app/internal/domain/errors"
)

var errorPrefix = "USER"

func ErrorCode(code string) errors.ErrorCode {
	return errors.ErrorCode(errorPrefix + "_" + code)
}

var ErrUserNotFound = errors.DomainErrorRegistry.Register(ErrorCode("NOT_FOUND"), "user not found")

// Internal/validation errors
var (
	ErrUserInvalidEmail          = errors.New(ErrorCode("INVALID_EMAIL"), "invalid email")
	ErrUserInvalidFirstname      = errors.New(ErrorCode("INVALID_FIRSTNAME"), "invalid firstname")
	ErrUserInvalidLastname       = errors.New(ErrorCode("INVALID_LASTNAME"), "invalid lastname")
	ErrUserInvalidHashedPassword = errors.New(ErrorCode("INVALID_HASHED_PASSWORD"), "invalid hashed password")
	ErrUserInvalidRefreshToken   = errors.New(ErrorCode("INVALID_REFRESH"), "invalid refresh token")
)
