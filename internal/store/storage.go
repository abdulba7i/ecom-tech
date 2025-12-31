package store

import (
	"context"

	"github.com/abdulba7i/ecom-tech/internal/model"
)

type TodoStorage interface {
	CreateTodo(ctx context.Context, m model.Todo) (model.Todo, error)
	GetTodo(ctx context.Context, id int) (model.Todo, error)
	UpdateTodo(ctx context.Context, id int, todoNew model.Todo) (model.Todo, error)
	List(ctx context.Context) ([]model.Todo, error)
	RemoveTodo(ctx context.Context, id int) error
}
