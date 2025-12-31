package service

import (
	"context"
	"errors"

	"github.com/abdulba7i/ecom-tech/internal/model"
	"github.com/abdulba7i/ecom-tech/internal/store/memory"
	"github.com/abdulba7i/ecom-tech/internal/validation"
)

func (s *Service) Update(ctx context.Context, id int, title, description string, done bool) (model.Todo, error) {
	if err := validation.ValidateTodo(title, description); err != nil {
		return model.Todo{}, err
	}

	todo := model.Todo{
		Title:       title,
		Description: description,
		Done:        done,
	}

	todoNew, err := s.store.UpdateTodo(ctx, id, todo)
	if err != nil {
		if errors.Is(err, memory.ErrTodoNotFound) {
			return model.Todo{}, validation.ErrNotFound
		}
		return model.Todo{}, err
	}

	return todoNew, nil
}
