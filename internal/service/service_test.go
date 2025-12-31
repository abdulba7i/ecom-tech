package service

import (
	"context"
	"testing"

	"github.com/abdulba7i/ecom-tech/internal/store/memory"
)

func TestCreateTodo_OK(t *testing.T) {
	store := memory.NewStore()
	svc := NewTodoService(store)

	todo, err := svc.Create(context.Background(), "title", "desc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if todo.ID == 0 {
		t.Fatal("expected non-zero ID")
	}

	if todo.Done {
		t.Fatal("new todo must be done=false")
	}
}

func TestCreateTodo_ValidationError(t *testing.T) {
	store := memory.NewStore()
	svc := NewTodoService(store)

	_, err := svc.Create(context.Background(), "", "desc")
	if err == nil {
		t.Fatal("expected validation error")
	}

	if IsValidationError(err) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	store := memory.NewStore()
	svc := NewTodoService(store)

	_, err := svc.Update(context.Background(), 999, "t", "d", false)
	if err == nil {
		t.Fatal("expected not found error")
	}
}

func TestDelete_OK(t *testing.T) {
	store := memory.NewStore()
	svc := NewTodoService(store)

	todo, _ := svc.Create(context.Background(), "t", "d")

	if err := svc.Delete(context.Background(), todo.ID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
