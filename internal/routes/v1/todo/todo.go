package todo

import (
	"net/http"
	"strings"

	"github.com/abdulba7i/ecom-tech/internal/api/handlers"
)

func NewTodoRouter(h *handlers.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/v1/todos")

		switch {
		// /api/v1/todos
		case path == "" || path == "/":
			switch r.Method {
			case http.MethodPost:
				h.CreateTodo(w, r)
			case http.MethodGet:
				h.ListTodos(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}

		// /api/v1/todos/{id}
		default:
			switch r.Method {
			case http.MethodGet:
				h.GetTodo(w, r)
			case http.MethodPut:
				h.UpdateTodo(w, r)
			case http.MethodDelete:
				h.DeleteTodo(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		}
	})
}
