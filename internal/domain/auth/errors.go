package auth

import "app/internal/domain/errors"

var errorPrefix = "AUTH"

func ErrorCode(code string) errors.ErrorCode {
	return errors.ErrorCode(errorPrefix + "_" + code)
}

var (
	ErrInvalidCredentials    = errors.DomainErrorRegistry.Register(ErrorCode("INVALID_CREDENTIALS"), "invalid credentials")
	ErrFailedToGenerateToken = errors.DomainErrorRegistry.Register(ErrorCode("FAILED_GENERATE_TOKEN"), "failed to generate token")
	ErrRegisterInvalidInput  = errors.DomainErrorRegistry.Register(ErrorCode("REGISTER_INVALID_INPUT"), "invalid input")
	ErrLoginInvalidInput     = errors.DomainErrorRegistry.Register(ErrorCode("LOGIN_INVALID_INPUT"), "invalid input")
	ErrHashingPassword       = errors.DomainErrorRegistry.Register(ErrorCode("HASHING_PASSWORD_FAILED"), "failed to hash password")
)
