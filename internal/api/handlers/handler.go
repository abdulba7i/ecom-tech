package handlers

import "github.com/abdulba7i/ecom-tech/internal/service"

type Handler struct {
	todoService service.TodoService
}

func New(todoService service.TodoService) *Handler {
	return &Handler{
		todoService: todoService,
	}
}
