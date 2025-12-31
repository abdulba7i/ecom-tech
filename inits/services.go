package inits

import (
	"github.com/abdulba7i/ecom-tech/internal/service"
	"github.com/abdulba7i/ecom-tech/internal/store/memory"
)

func Service(store *memory.Store) *service.Service {
	return service.NewTodoService(store)
}
