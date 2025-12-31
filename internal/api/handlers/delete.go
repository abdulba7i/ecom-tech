package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/abdulba7i/ecom-tech/internal/utils"
)

func (h *Handler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	id, err := utils.GetIDFromPath(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.todoService.Delete(ctx, id); err != nil {
		handleServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusOK, "task deleted successfully")
}
