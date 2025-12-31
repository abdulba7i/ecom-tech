package inits

import (
	"github.com/abdulba7i/ecom-tech/internal/api/handlers"
	"github.com/abdulba7i/ecom-tech/internal/service"
)

func Handler(service *service.Service) *handlers.Handler {
	return handlers.New(service)
}
