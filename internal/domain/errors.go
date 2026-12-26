package domain

import "errors"

var (
	ErrInvalidInput         = errors.New("invalid input")
	ErrUnauthorized         = errors.New("unauthorized")
	ErrForbidden            = errors.New("forbidden")
	ErrUserNotFound         = errors.New("user not found")
	ErrUserAlreadyExists    = errors.New("user already exists")
	ErrSessionNotFound      = errors.New("session not found")
	ErrDocumentNotFound     = errors.New("document not found")
	ErrFileTooLarge         = errors.New("file too large")
	ErrJSONTooLarge         = errors.New("JSON data too large")
	ErrCommitOutcomeUnknown = errors.New("commit outcome unknown")
)
