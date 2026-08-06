package domain

import (
	"strings"
	"time"
)

type Status string

const (
	StatusOpen   Status = "open"
	StatusClosed Status = "closed"
)

type Task struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      Status     `json:"status"`
	Priority    int        `json:"priority"`
	Tags        []string   `json:"tags"`
	CreatedAt   time.Time  `json:created_at`
	ClosedAt    *time.Time `json:closed_at,omitempty`
}

func NewTask(id int, title string, description string, priority int, tags []string) Task {
	if priority < 1 || priority > 5 {
		priority = 3
	}
	tagCopy := make([]string, len(tags))
	copy(tagCopy, tags)

	return Task{
		ID:          id,
		Title:       strings.TrimSpace(title),
		Description: strings.TrimSpace(description),
		Status:      StatusOpen,
		Priority:    priority,
		Tags:        tagCopy,
		CreatedAt:   time.Now(),
		ClosedAt:    nil,
	}
}

func (t *Task) Close() {
	now := time.Now()
	t.Status = StatusClosed
	t.ClosedAt = &now
}

func (t Task) IsClosed() bool {
	return t.Status == StatusClosed
}

func (t Task) Matches(query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}

	if strings.Contains(strings.ToLower(t.Title), q) {
		return true
	}

	if strings.Contains(strings.ToLower(t.Description), q) {
		return true
	}

	for _, tag := range t.Tags {
		if strings.Contains(strings.ToLower(tag), q) {
			return true
		}
	}
	return false
}
