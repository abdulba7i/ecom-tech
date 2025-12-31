package handlers

import (
	"errors"
	"net/http"

	"github.com/abdulba7i/ecom-tech/internal/utils"
	"github.com/abdulba7i/ecom-tech/internal/validation"
)

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, validation.ErrNotFound):
		utils.WriteError(w, http.StatusNotFound, err.Error())

	case errors.Is(err, validation.ErrValidation):
		utils.WriteError(w, http.StatusBadRequest, err.Error())

	default:
		utils.WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
