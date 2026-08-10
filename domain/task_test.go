package domain

import "testing"

func TestNewTask_DefaultPriority(t *testing.T) {
	task := NewTask(1, "hello", "world", 99, []string{"go"})
	if task.Priority != 3 {
		t.Fatalf("expected default priority 3 but got:%v", task.Priority)
	}
	if task.Status != StatusOpen {
		t.Fatalf("expected open status got:%v", task.Status)
	}
}

func TestTaskClose(t *testing.T) {
	task := NewTask(1, "a", "b", 2, nil)
	task.Close()

	if task.Status != StatusClosed {
		t.Fatalf("expected closed status but got: %v", task.Status)
	}

	if task.ClosedAt == nil {
		t.Fatalf("expected closed at to be set")
	}
}

func TestTaskMatches(t *testing.T) {
	task := NewTask(1, "Fix Bugs", "Updage backend handler", 2, []string{"go", "api"})

	tests := []struct {
		name  string
		query string
		want  bool
	}{
		{"title", "bug", true},
		{"description", "backend", true},
		{"tag", "api", true},
		{"miss", "python", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := task.Matches(tt.query)
			if got != tt.want {
				t.Fatalf("query: %v, got result: %v, should get: %v", tt.query, got, tt.want)
			}
		})
	}
}
