package domain

import "errors"

var (
	ErrNotFound             = errors.New("link not found")
	ErrInvalidURL           = errors.New("invalid URL")
	ErrCodeTooLong          = errors.New("generated code exceeds maximum length")
	ErrCodeOverflow         = errors.New("code value overflows integer")
	ErrInvalidCodeLength    = errors.New("code length must be between 6 and 8 characters")
	ErrInvalidCodeCharacter = errors.New("code contains invalid character")
	ErrURLTooLong           = errors.New("URL exceeds maximum length of 500 bytes")
)
