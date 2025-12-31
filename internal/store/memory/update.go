package memory

import (
	"context"

	"github.com/abdulba7i/ecom-tech/internal/model"
)

func (s *Store) UpdateTodo(ctx context.Context, id int, todoNew model.Todo) (model.Todo, error) {
	select {
	case <-ctx.Done():
		return model.Todo{}, ctx.Err()
	default:
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.todos[id]
	if !ok {
		return model.Todo{}, ErrTodoNotFound
	}

	todoNew.ID = id
	s.todos[id] = todoNew

	return todoNew, nil
}
