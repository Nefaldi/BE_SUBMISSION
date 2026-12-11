package service

import "errors"

var (
	ErrEmailAlreadyExists = errors.New("email is already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidInput       = errors.New("invalid input")
	ErrNotFound           = errors.New("resource not found")
	ErrConflict           = errors.New("resource conflict")
	ErrForbidden          = errors.New("forbidden")
	ErrOutOfStock         = errors.New("book is out of stock")
	ErrExternalAPI        = errors.New("external API unavailable")
)
