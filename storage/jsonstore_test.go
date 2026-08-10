package storage

import (
	"IssueLite/domain"
	"path/filepath"
	"testing"
)

func TestJSONStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasks.json")

	store := NewJSONStore(path)

	original := []domain.Task{
		domain.NewTask(1, "Fix bug", "desc", 4, []string{"go"}),
		domain.NewTask(2, "Write docs", "docs", 2, []string{"writing"}),
	}

	if err := store.Save(original); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if len(loaded) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(loaded))
	}

	if loaded[0].ID != 1 || loaded[1].ID != 2 {
		t.Fatalf("unexpected loaded tasks")
	}
}
