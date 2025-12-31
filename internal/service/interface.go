package service

import (
	"context"

	"github.com/abdulba7i/ecom-tech/internal/model"
)

type TodoService interface {
	Create(ctx context.Context, title, description string) (model.Todo, error)
	Todo(ctx context.Context, id int) (model.Todo, error)
	Update(ctx context.Context, id int, title, description string, done bool) (model.Todo, error)
	Delete(ctx context.Context, id int) error
	Todos(ctx context.Context) ([]model.Todo, error)
}
