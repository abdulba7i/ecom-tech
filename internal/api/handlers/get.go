package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/abdulba7i/ecom-tech/internal/api/dto"
	"github.com/abdulba7i/ecom-tech/internal/utils"
)

func (h *Handler) GetTodo(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	id, err := utils.GetIDFromPath(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}

	todo, err := h.todoService.Todo(ctx, id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusOK, dto.TodoResponse(todo))
}

func (h *Handler) ListTodos(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	todos, err := h.todoService.Todos(ctx)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	resp := make([]dto.TodoResponse, 0, len(todos))
	for _, t := range todos {
		resp = append(resp, dto.ToTodoResponse(t))
	}

	utils.WriteJSON(w, http.StatusOK, resp)
}
