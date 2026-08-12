package main

import (
	"IssueLite/domain"
	"IssueLite/internal/search"
	"IssueLite/service"
	"IssueLite/storage"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

const dataFile = "tasks.json"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	store := storage.NewJSONStore(dataFile)

	tasks, err := store.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "load error:", err)
		os.Exit(1)
	}

	tracker := service.NewTrackerFromTasks(tasks)

	switch os.Args[1] {
	case "add":
		if err := runAdd(tracker, store, os.Args[2:]); err != nil {
			exitErr(err)
		}

	case "list":
		runList(tracker)

	case "show":
		if err := runShow(tracker, os.Args[2:]); err != nil {
			exitErr(err)
		}

	case "close":
		if err := runClose(tracker, store, os.Args[2:]); err != nil {
			exitErr(err)
		}

	case "delete":
		if err := runDelete(tracker, store, os.Args[2:]); err != nil {
			exitErr(err)
		}

	case "search":
		runSearch(tracker, os.Args[2:])

	case "searchc":
		if err := runConcurrentSearch(tracker, os.Args[2:]); err != nil {
			exitErr(err)
		}

	case "stats":
		runStats(tracker)

	case "version":
		fmt.Println("IssueLite v1.1")

	default:
		printUsage()
		os.Exit(1)
	}
}

func runAdd(
	tracker *service.Tracker,
	store storage.Store,
	args []string,
) error {

	fs := flag.NewFlagSet("add", flag.ContinueOnError)

	title := fs.String(
		"title",
		"",
		"task title",
	)

	desc := fs.String(
		"desc",
		"",
		"task description",
	)

	priority := fs.Int(
		"priority",
		3,
		"priority 1-5",
	)

	tags := fs.String(
		"tags",
		"",
		"comma-separated tags",
	)

	if err := fs.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*title) == "" {
		return fmt.Errorf("title is required")
	}

	task := tracker.Create(
		*title,
		*desc,
		*priority,
		parseTags(*tags),
	)

	if err := store.Save(tracker.Snapshot()); err != nil {
		return err
	}

	fmt.Println("created task:")
	printTask(task)

	return nil
}

func runList(tracker *service.Tracker) {
	tasks := tracker.List()

	if len(tasks) == 0 {
		fmt.Println("no tasks found")
		return
	}

	printTasks(tasks)
}

func runShow(
	tracker *service.Tracker,
	args []string,
) error {

	fs := flag.NewFlagSet(
		"show",
		flag.ContinueOnError,
	)

	id := fs.Int(
		"id",
		0,
		"task id",
	)

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *id <= 0 {
		return fmt.Errorf("valid id is required")
	}

	task, ok := tracker.Get(*id)

	if !ok {
		return service.ErrTaskNotFound
	}

	printTask(task)

	return nil
}

func runClose(
	tracker *service.Tracker,
	store storage.Store,
	args []string,
) error {

	fs := flag.NewFlagSet(
		"close",
		flag.ContinueOnError,
	)

	id := fs.Int(
		"id",
		0,
		"task id",
	)

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *id <= 0 {
		return fmt.Errorf("valid id is required")
	}

	if err := tracker.Close(*id); err != nil {
		return err
	}

	return store.Save(tracker.Snapshot())
}

func runDelete(
	tracker *service.Tracker,
	store storage.Store,
	args []string,
) error {

	fs := flag.NewFlagSet(
		"delete",
		flag.ContinueOnError,
	)

	id := fs.Int(
		"id",
		0,
		"task id",
	)

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *id <= 0 {
		return fmt.Errorf("valid id is required")
	}

	if err := tracker.Delete(*id); err != nil {
		return err
	}

	return store.Save(tracker.Snapshot())
}

func runSearch(
	tracker *service.Tracker,
	args []string,
) {

	fs := flag.NewFlagSet(
		"search",
		flag.ContinueOnError,
	)

	query := fs.String(
		"q",
		"",
		"search query",
	)

	if err := fs.Parse(args); err != nil {
		exitErr(err)
	}

	if strings.TrimSpace(*query) == "" {
		exitErr(fmt.Errorf("query is required"))
	}

	results := tracker.Search(*query)

	if len(results) == 0 {
		fmt.Println("no matches found")
		return
	}

	printTasks(results)
}

func runConcurrentSearch(
	tracker *service.Tracker,
	args []string,
) error {

	fs := flag.NewFlagSet(
		"searchc",
		flag.ContinueOnError,
	)

	query := fs.String(
		"q",
		"",
		"search query",
	)

	timeout := fs.Duration(
		"timeout",
		2*time.Second,
		"maximum search duration",
	)

	workers := fs.Int(
		"workers",
		4,
		"number of worker goroutines",
	)

	if err := fs.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*query) == "" {
		return fmt.Errorf("query is required")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		*timeout,
	)
	defer cancel()

	results, err := search.ConcurrentSearch(
		ctx,
		tracker.Snapshot(),
		*query,
		*workers,
	)

	if err != nil {
		return err
	}

	if len(results) == 0 {
		fmt.Println("no matches found")
		return nil
	}

	printTasks(results)

	return nil
}

func runStats(tracker *service.Tracker) {
	stats := tracker.Stats()

	fmt.Printf(
		"open: %d\nclosed: %d\n",
		stats[domain.StatusOpen],
		stats[domain.StatusClosed],
	)
}

func parseTags(raw string) []string {
	raw = strings.TrimSpace(raw)

	if raw == "" {
		return nil
	}

	parts := strings.Split(raw, ",")

	tags := make([]string, 0, len(parts))

	for _, part := range parts {
		tag := strings.TrimSpace(part)

		if tag != "" {
			tags = append(tags, tag)
		}
	}

	return tags
}

func printTask(task domain.Task) {
	fmt.Printf("ID: %d\n", task.ID)
	fmt.Printf("Title: %s\n", task.Title)
	fmt.Printf("Description: %s\n", task.Description)
	fmt.Printf("Status: %s\n", task.Status)
	fmt.Printf("Priority: %d\n", task.Priority)
	fmt.Printf("Tags: %v\n", task.Tags)

	fmt.Printf(
		"CreatedAt: %s\n",
		task.CreatedAt.Format(time.RFC3339),
	)

	if task.ClosedAt != nil {
		fmt.Printf(
			"ClosedAt: %s\n",
			task.ClosedAt.Format(time.RFC3339),
		)
	}

	fmt.Println("---")
}

func printTasks(tasks []domain.Task) {
	for _, task := range tasks {
		printTask(task)
	}
}

func printUsage() {
	fmt.Println(`IssueLite commands:
  add      -title "Fix bug" -desc "..." -priority 3 -tags go,backend
  list
  show     -id 1
  close    -id 1
  delete   -id 1
  search   -q bug
  searchc  -q bug -timeout 2s -workers 4
  stats
  version`)
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
