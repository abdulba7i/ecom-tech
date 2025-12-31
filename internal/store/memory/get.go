package memory

import (
	"context"

	"github.com/abdulba7i/ecom-tech/internal/model"
)

func (s *Store) GetTodo(ctx context.Context, id int) (model.Todo, error) {
	select {
	case <-ctx.Done():
		return model.Todo{}, ctx.Err()
	default:
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	todo, ok := s.todos[id]
	if !ok {
		return model.Todo{}, ErrTodoNotFound
	}

	return todo, nil
}

func (s *Store) List(ctx context.Context) ([]model.Todo, error) {
	select {
	case <-ctx.Done():
		return []model.Todo{}, ctx.Err()
	default:
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]model.Todo, 0, len(s.todos))
	for _, todo := range s.todos {
		result = append(result, todo)
	}

	return result, nil
}
