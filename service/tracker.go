package service

import (
	"IssueLite/domain"
	"errors"
	"sort"
	"sync"
)

var ErrTaskNotFound = errors.New("task not found")

type Tracker struct {
	mu     sync.RWMutex
	nextID int
	tasks  map[int]domain.Task
}

func NewTracker() *Tracker {
	return &Tracker{
		nextID: 1,
		tasks:  make(map[int]domain.Task),
	}
}

func NewTrackerFromTasks(tasks []domain.Task) *Tracker {
	tr := NewTracker()

	maxID := 0

	for _, task := range tasks {
		tr.tasks[task.ID] = task

		if task.ID > maxID {
			maxID = task.ID
		}
	}

	tr.nextID = maxID + 1

	return tr
}

func (tr *Tracker) Create(
	title string,
	description string,
	priority int,
	tags []string,
) domain.Task {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	task := domain.NewTask(
		tr.nextID,
		title,
		description,
		priority,
		tags,
	)

	tr.tasks[task.ID] = task
	tr.nextID++

	return task
}

func (tr *Tracker) List() []domain.Task {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	result := make([]domain.Task, 0, len(tr.tasks))

	for _, task := range tr.tasks {
		result = append(result, task)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

func (tr *Tracker) Get(id int) (domain.Task, bool) {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	task, ok := tr.tasks[id]

	return task, ok
}

func (tr *Tracker) Close(id int) error {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	task, ok := tr.tasks[id]

	if !ok {
		return ErrTaskNotFound
	}

	task.Close()
	tr.tasks[id] = task

	return nil
}

func (tr *Tracker) Delete(id int) error {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	if _, ok := tr.tasks[id]; !ok {
		return ErrTaskNotFound
	}

	delete(tr.tasks, id)

	return nil
}

func (tr *Tracker) Search(query string) []domain.Task {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	result := make([]domain.Task, 0)

	for _, task := range tr.tasks {
		if task.Matches(query) {
			result = append(result, task)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

func (tr *Tracker) Stats() map[domain.Status]int {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	stats := map[domain.Status]int{
		domain.StatusOpen:   0,
		domain.StatusClosed: 0,
	}

	for _, task := range tr.tasks {
		stats[task.Status]++
	}

	return stats
}

func (tr *Tracker) Snapshot() []domain.Task {
	return tr.List()
}
