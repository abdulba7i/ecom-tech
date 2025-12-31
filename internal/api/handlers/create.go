package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/abdulba7i/ecom-tech/internal/api/dto"
	"github.com/abdulba7i/ecom-tech/internal/utils"
)

func (h *Handler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	var req dto.CreateTodoRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}

	todo, err := h.todoService.Create(ctx, req.Title, req.Description)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, dto.TodoResponse(todo))
}
