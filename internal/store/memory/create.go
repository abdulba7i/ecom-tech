package memory

import (
	"context"

	"github.com/abdulba7i/ecom-tech/internal/model"
)

func (s *Store) CreateTodo(ctx context.Context, m model.Todo) (model.Todo, error) {
	select {
	case <-ctx.Done():
		return model.Todo{}, ctx.Err()
	default:
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	todo := model.Todo{
		ID:          s.nextID,
		Title:       m.Title,
		Description: m.Description,
		// поле m.Done не трогаем, так как true будет только тогда, когда она будет выполнена
	}

	s.todos[todo.ID] = todo
	/*
		проверка на дублирование идентификатора в коде нет,
		так как в коде такое не может произойти по причине генерации ID
	*/
	// TODO: возможно и стоить добавить локальную функцию для формальной проверки (хотя толку от неё - 0)
	s.nextID++

	return todo, nil
}
