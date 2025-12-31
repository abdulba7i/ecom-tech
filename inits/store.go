package inits

import "github.com/abdulba7i/ecom-tech/internal/store/memory"

func Store() *memory.Store {
	return memory.NewStore()
}
