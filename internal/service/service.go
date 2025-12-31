package service

import "github.com/abdulba7i/ecom-tech/internal/store"

type Service struct {
	store store.TodoStorage
}

func NewTodoService(store store.TodoStorage) *Service {
	return &Service{store: store}
}
