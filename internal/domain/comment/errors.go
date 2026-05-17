package comment

import (
	"app/internal/domain/errors"
)

var errorPrefix = "COMMENT"

func ErrorCode(code string) errors.ErrorCode {
	return errors.ErrorCode(errorPrefix + "_" + code)
}

var ErrCommentNotFound = errors.DomainErrorRegistry.Register(ErrorCode("NOT_FOUND"), "comment not found")

var (
	ErrCommentInvalidContent  = errors.New(ErrorCode("INVALID_CONTENT"), "comment invalid content")
	ErrCommentInvalidAuthorID = errors.New(ErrorCode("INVALID_AUTHOR_ID"), "comment invalid author id")
	ErrCommentInvalidPostID   = errors.New(ErrorCode("INVALID_POST_ID"), "comment invalid post id")
)
