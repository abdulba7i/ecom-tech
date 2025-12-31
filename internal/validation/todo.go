package validation

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrValidation = errors.New("validation error")
)

const (
	MaxTitleLen       = 200
	MaxDescriptionLen = 1000
)

func ValidateTodo(title, description string) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("%w: title must not be empty", ErrValidation)
	}

	if len([]rune(title)) > MaxTitleLen {
		return fmt.Errorf("%w: title cannot be too long", ErrValidation)
	}

	if len([]rune(description)) > MaxDescriptionLen {
		return fmt.Errorf("%w: description cannot be too long", ErrValidation)
	}

	return nil
}
