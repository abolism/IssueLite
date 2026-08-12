package search

import (
	"IssueLite/domain"
	"context"
	"sort"
	"sync"
)

func ConcurrentSearch(
	ctx context.Context,
	tasks []domain.Task,
	query string,
	workers int,
) ([]domain.Task, error) {

	if workers < 1 {
		workers = 1
	}

	jobs := make(chan domain.Task)
	results := make(chan domain.Task, len(tasks))

	var wg sync.WaitGroup

	wg.Add(workers)

	// Start worker goroutines.
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case task, ok := <-jobs:
					if !ok {
						return
					}

					if task.Matches(query) {
						select {
						case results <- task:
						case <-ctx.Done():
							return
						}
					}
				}
			}
		}()
	}

	// Send tasks to the workers.
	go func() {
		defer close(jobs)

		for _, task := range tasks {
			select {
			case <-ctx.Done():
				return

			case jobs <- task:
			}
		}
	}()

	// Close results after every worker has finished.
	go func() {
		wg.Wait()
		close(results)
	}()

	matches := make([]domain.Task, 0)

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()

		case task, ok := <-results:
			if !ok {
				sort.Slice(matches, func(i, j int) bool {
					return matches[i].ID < matches[j].ID
				})

				return matches, nil
			}

			matches = append(matches, task)
		}
	}
}
