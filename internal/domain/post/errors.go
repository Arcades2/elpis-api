package post

import (
	"app/internal/domain/errors"
)

var errorPrefix = "POST"

func ErrorCode(code string) errors.ErrorCode {
	return errors.ErrorCode(errorPrefix + "_" + code)
}

var (
	ErrPostNotFound       = errors.DomainErrorRegistry.Register(ErrorCode("NOT_FOUND"), "post not found")
	ErrPostAuthorNotFound = errors.DomainErrorRegistry.Register(ErrorCode("AUTHOR_NOT_FOUND"), "post author not found")
	ErrAlreadyPostedToday = errors.DomainErrorRegistry.Register(ErrorCode("ALREADY_POSTED_TODAY"), "already posted today")
)

var (
	ErrPostInvalidURL      = errors.New(ErrorCode("INVALID_URL"), "post invalid url")
	ErrPostInvalidContent  = errors.New(ErrorCode("INVALID_CONTENT"), "post invalid content")
	ErrPostInvalidAuthorID = errors.New(ErrorCode("INVALID_AUTHOR_ID"), "post invalid author id")
)
