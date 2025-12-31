package validation

import "testing"

func TestValidateTodo_OK(t *testing.T) {
	err := ValidateTodo("title", "description")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestValidateTodo_EmptyTitle(t *testing.T) {
	err := ValidateTodo("", "desc")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestValidateTodo_LongTitle(t *testing.T) {
	longTitle := make([]rune, MaxTitleLen+1)
	for i := range longTitle {
		longTitle[i] = 'a'
	}

	err := ValidateTodo(string(longTitle), "desc")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestValidateTodo_LongDescription(t *testing.T) {
	longDescription := make([]rune, MaxDescriptionLen+1)
	for i := range longDescription {
		longDescription[i] = 'a'
	}

	err := ValidateTodo(string("title"), string(longDescription))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
