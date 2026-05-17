package errors

import (
	"net/http"

	"app/internal/domain/auth"
	"app/internal/domain/errors"
	"app/internal/domain/post"
	"app/internal/domain/user"
)

func init() {
	// AUTH
	HTTPStatusMap[auth.ErrInvalidCredentials.Code] = http.StatusUnauthorized
	HTTPStatusMap[auth.ErrFailedToGenerateToken.Code] = http.StatusInternalServerError
	HTTPStatusMap[auth.ErrRegisterInvalidInput.Code] = http.StatusBadRequest
	HTTPStatusMap[auth.ErrLoginInvalidInput.Code] = http.StatusBadRequest
	HTTPStatusMap[auth.ErrHashingPassword.Code] = http.StatusInternalServerError

	// POST
	HTTPStatusMap[post.ErrPostNotFound.Code] = http.StatusNotFound
	HTTPStatusMap[post.ErrPostAuthorNotFound.Code] = http.StatusBadRequest
	HTTPStatusMap[post.ErrAlreadyPostedToday.Code] = http.StatusConflict

	// USER
	HTTPStatusMap[user.ErrUserNotFound.Code] = http.StatusNotFound

	// CHECK
	EnsureAllErrorsMapped(errors.DomainErrorRegistry.AllCodes())
}
