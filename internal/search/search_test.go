package search

import (
	"IssueLite/domain"
	"context"
	"errors"
	"testing"
)

func TestConcurrentSearch(t *testing.T) {
	tasks := []domain.Task{
		domain.NewTask(
			1,
			"Fix bug",
			"backend issue",
			3,
			[]string{"go"},
		),

		domain.NewTask(
			2,
			"Write docs",
			"api documentation",
			2,
			[]string{"docs"},
		),

		domain.NewTask(
			3,
			"Refactor",
			"cleanup code",
			2,
			[]string{"code"},
		),
	}

	results, err := ConcurrentSearch(
		context.Background(),
		tasks,
		"docs",
		2,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	if results[0].ID != 2 {
		t.Fatalf("expected task ID 2, got %d", results[0].ID)
	}
}

func TestConcurrentSearchCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	// Cancel immediately.
	cancel()

	tasks := []domain.Task{
		domain.NewTask(
			1,
			"Fix bug",
			"backend issue",
			3,
			[]string{"go"},
		),
	}

	_, err := ConcurrentSearch(
		ctx,
		tasks,
		"bug",
		2,
	)

	if err == nil {
		t.Fatal("expected an error")
	}

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected context.Canceled, got %v",
			err,
		)
	}
}
