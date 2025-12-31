package routes

import (
	"net/http"

	v1todo "github.com/abdulba7i/ecom-tech/internal/routes/v1/todo"

	"github.com/abdulba7i/ecom-tech/internal/api/handlers"
	"github.com/abdulba7i/ecom-tech/internal/api/middlewares"
)

func NewRouter(todoHandler *handlers.Handler) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/api/v1/", v1todo.NewTodoRouter(todoHandler))

	return middlewares.Logger(mux)
}
