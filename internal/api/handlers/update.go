package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/abdulba7i/ecom-tech/internal/api/dto"
	"github.com/abdulba7i/ecom-tech/internal/utils"
)

func (h *Handler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	id, err := utils.GetIDFromPath(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid id")
	}

	var req dto.UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}

	todo, err := h.todoService.Update(ctx, id, req.Title, req.Description, req.Done)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusOK, dto.ToTodoResponse(todo))
}
