package service

import (
	"context"
	"errors"

	"github.com/abdulba7i/ecom-tech/internal/model"
	"github.com/abdulba7i/ecom-tech/internal/store/memory"
	"github.com/abdulba7i/ecom-tech/internal/validation"
)

func (s *Service) Todo(ctx context.Context, id int) (model.Todo, error) {
	todo, err := s.store.GetTodo(ctx, id)
	if err != nil {
		if errors.Is(err, memory.ErrTodoNotFound) {
			return model.Todo{}, validation.ErrNotFound
		}
		return model.Todo{}, err
	}

	return todo, nil
}

func (s *Service) Todos(ctx context.Context) ([]model.Todo, error) {
	return s.store.List(ctx)
}
