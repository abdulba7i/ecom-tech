package memory

import (
	"sync"

	"github.com/abdulba7i/ecom-tech/internal/model"
)

type Store struct {
	todos  map[int]model.Todo
	nextID int
	mu     sync.RWMutex
}

func NewStore() *Store {
	return &Store{
		todos:  make(map[int]model.Todo),
		nextID: 1,
		// mu уже имеет нулевое значение
	}
}
