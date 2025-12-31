package service

import "errors"

var (
	ErrNotFound   = errors.New("todo not found")
	ErrValidation = errors.New("validation error")
)

// функции для unit-тестирования
func IsValidationError(err error) bool {
	return errors.Is(err, ErrValidation)
}

func IsNotFoundError(err error) bool {
	return errors.Is(err, ErrNotFound)
}
