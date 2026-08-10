package service

import (
	"IssueLite/domain"
	"testing"
)

func TestTrackerCreateListGetCloseDelete(t *testing.T) {
	tr := NewTracker()

	task := tr.Create("Fix bugs", "details", 4, []string{"go"})
	if task.ID != 1 {
		t.Fatalf("expected ID: 1, but got: %v", task.ID)
	}

	got, ok := tr.Get(1)
	if !ok {
		t.Fatalf("expected task to exist")
	}

	if got.Title != "Fix bugs" {
		t.Fatalf("unexpected title %v", got.Title)
	}

	if err := tr.Close(1); err != nil {
		t.Fatalf("close failed: %v", err)
	}

	closed, ok := tr.Get(1)
	if !ok || closed.Status != domain.StatusClosed {
		t.Fatalf("expected closed task")
	}

	if err := tr.Delete(1); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	if _, ok := tr.Get(1); ok {
		t.Fatalf("expected task to be deleted")
	}
}

func TestTrackerSearchAndStats(t *testing.T) {
	tr := NewTracker()
	tr.Create("Fix bug", "backend issue", 3, []string{"go"})
	tr.Create("Write docs", "api docs", 2, []string{"docs"})
	tr.Close(1)

	results := tr.Search("docs")
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	stats := tr.Stats()
	if stats[domain.StatusOpen] != 1 {
		t.Fatalf("expected 1 open task, got %d", stats[domain.StatusOpen])
	}

	if stats[domain.StatusClosed] != 1 {
		t.Fatalf("expected 1 closed task, got %d", stats[domain.StatusClosed])
	}
}
