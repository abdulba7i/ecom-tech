package service

import (
	"context"

	"github.com/abdulba7i/ecom-tech/internal/model"
	"github.com/abdulba7i/ecom-tech/internal/validation"
)

func (s *Service) Create(ctx context.Context, title, description string) (model.Todo, error) {
	if err := validation.ValidateTodo(title, description); err != nil {
		return model.Todo{}, err
	}

	todo := model.Todo{
		Title:       title,
		Description: description,
		Done:        false,
	}

	return s.store.CreateTodo(ctx, todo)
}
