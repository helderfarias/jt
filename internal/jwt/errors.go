package jwt

import "errors"

var (
	ErrInvalidFormat = errors.New("invalid JWT format")
	ErrInvalidBase64 = errors.New("invalid base64url encoding")
	ErrInvalidJSON   = errors.New("invalid JSON")
)
