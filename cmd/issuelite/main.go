package main

import (
	"IssueLite/domain"
	"IssueLite/service"
	"IssueLite/storage"
	"flag"
	"fmt"
	"os"
	"strings"
	// "issuelite/service"
	// "issuelite/storage"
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
	case "stats":
		runStats(tracker)
	case "version":
		fmt.Println("IssueLite v1.0")
	default:
		printUsage()
		os.Exit(1)
	}
}

func runAdd(tracker *service.Tracker, store storage.Store, args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	title := fs.String("title", "", "task title")
	desc := fs.String("desc", "", "task description")
	priority := fs.Int("priority", 3, "task priority 1-5")
	tags := fs.String("tags", "", "comma-separated tags")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*title) == "" {
		return fmt.Errorf("title is required")
	}

	task := tracker.Create(*title, *desc, *priority, parseTags(*tags))
	if err := store.Save(tracker.SnapShot()); err != nil {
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

func runShow(tracker *service.Tracker, args []string) error {
	fs := flag.NewFlagSet("show", flag.ContinueOnError)
	id := fs.Int("id", -1, "task id")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *id < 0 {
		return fmt.Errorf("invalid ID")
	}

	task, ok := tracker.Get(*id)

	if !ok {
		return service.ErrTaskNotFound
	}

	printTask(task)
	return nil
}

func runClose(tracker *service.Tracker, store storage.Store, args []string) error {
	fs := flag.NewFlagSet("delete", flag.ContinueOnError)
	id := fs.Int("id", -1, "task id")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *id < 0 {
		return fmt.Errorf("invalid id")
	}

	if err := tracker.Delete(*id); err != nil {
		return err
	}

	return store.Save(tracker.SnapShot())
}

func runDelete(tracker *service.Tracker, store storage.Store, args []string) error {
	fs := flag.NewFlagSet("delete", flag.ContinueOnError)
	id := fs.Int("id", 0, "task id")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *id <= 0 {
		return fmt.Errorf("valid id is required")
	}

	if err := tracker.Delete(*id); err != nil {
		return err
	}

	return store.Save(tracker.SnapShot())
}

func runSearch(tracker *service.Tracker, args []string) {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	query := fs.String("q", "", "search query")

	if err := fs.Parse(args); err != nil {
		exitErr(err)
	}

	if strings.TrimSpace(*query) == "" {
		exitErr(fmt.Errorf("invalid query"))
	}

	results := tracker.Search(*query)

	if len(results) == 0 {
		fmt.Println("no matches found")
		return
	}

	printTasks(results)
}

func runStats(tracker *service.Tracker) {
	stats := tracker.Stats()
	fmt.Printf("open: %d \nclosed: %d", stats[domain.StatusOpen], stats[domain.StatusClosed])
}

func parseTags(s string) []string {
	raw := strings.TrimSpace(s)
	if raw == "" {
		return nil
	}

	parts := strings.Split(raw, ",")
	tags := make([]string, 0, len(parts))

	for _, p := range parts {
		part := strings.TrimSpace(p)
		if part != "" {
			tags = append(tags, part)
		}
	}
	return tags
}

func printTask(task domain.Task) {
	fmt.Printf("ID: %v\n", task.ID)
	fmt.Printf("Title: %v\n", task.Title)
	fmt.Printf("Descriptions: %v\n", task.Description)
	fmt.Printf("Status: %v\n", task.Status)
	fmt.Printf("Priority: %v\n", task.Priority)
	fmt.Printf("Tags: %v\n", task.Tags)
	fmt.Printf("Created At: %v\n", task.CreatedAt)
	if task.ClosedAt != nil {
		fmt.Printf("Closed At: %v\n", task.ClosedAt)
	} else {
		fmt.Printf("Task is not closed.\n")
	}
	fmt.Println("----")
}

func printTasks(tasks []domain.Task) {
	for _, task := range tasks {
		printTask(task)
	}
}

func printUsage() {
	fmt.Println(`IssueLite commands: 
	add -title "Fix bug" -desc "..." -priority 3 -tags go,backend 
	list 
	show -id 1 
	close -id 1 
	delete -id 1 
	search -q bug 
	stats 
	version`)
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
