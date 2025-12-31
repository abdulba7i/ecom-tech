package service

import (
	"context"
	"errors"

	"github.com/abdulba7i/ecom-tech/internal/store/memory"
	"github.com/abdulba7i/ecom-tech/internal/validation"
)

func (s *Service) Delete(ctx context.Context, id int) error {
	err := s.store.RemoveTodo(ctx, id)
	if err != nil {
		if errors.Is(err, memory.ErrTodoNotFound) {
			return validation.ErrNotFound
		}
		return err
	}
	return nil
}
