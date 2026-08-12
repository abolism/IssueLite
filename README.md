# IssueLite

A small, production-style CLI issue tracker built in Go as a hands-on project for learning Go and preparing for Go software engineering interviews.

IssueLite was designed around the core topics from *The Go Programming Language* by Alan A. A. Donovan and Brian W. Kernighan, with an emphasis on writing idiomatic Go rather than simply learning syntax in isolation.

## Features

* Create tasks with title, description, priority, and tags
* List all tasks
* Show an individual task
* Close tasks
* Delete tasks
* Search tasks by title, description, or tag
* Persist tasks to JSON
* Load existing tasks automatically on startup
* Thread-safe task management with `sync.RWMutex`
* Concurrent task searching with goroutines and channels
* Search cancellation and timeouts using `context`
* Unit and table-driven tests
* Race detection support with `go test -race`

## Project Structure

```text
issuelite/
├── cmd/
│   └── issuelite/
│       └── main.go
├── domain/
│   ├── task.go
│   └── task_test.go
├── service/
│   ├── tracker.go
│   └── tracker_test.go
├── storage/
│   ├── store.go
│   ├── jsonstore.go
│   └── jsonstore_test.go
├── internal/
│   └── search/
│       ├── search.go
│       └── search_test.go
├── go.mod
└── tasks.json
```

### Package responsibilities

**`domain`**
Contains the core task model and task-related behavior.

**`service`**
Contains the application's business logic and in-memory task management.

**`storage`**
Defines the storage interface and provides a JSON file implementation.

**`internal/search`**
Contains the concurrent search implementation using goroutines, channels, and context.

**`cmd/issuelite`**
Contains the CLI entry point and command handling.

## Requirements

* Go 1.22 or newer
* Git

Check your Go installation:

```bash
go version
```

## Getting Started

Clone the repository:

```bash
git clone https://github.com/<your-username>/issuelite.git
cd issuelite
```

Run the application:

```bash
go run ./cmd/issuelite
```

Display the version:

```bash
go run ./cmd/issuelite version
```

## Usage

### Create a task

```bash
go run ./cmd/issuelite add \
  -title "Fix parser bug" \
  -desc "Handle nil pointer in parser" \
  -priority 4 \
  -tags go,backend
```

### List tasks

```bash
go run ./cmd/issuelite list
```

### Show a task

```bash
go run ./cmd/issuelite show -id 1
```

### Close a task

```bash
go run ./cmd/issuelite close -id 1
```

### Delete a task

```bash
go run ./cmd/issuelite delete -id 1
```

### Search tasks

```bash
go run ./cmd/issuelite search -q parser
```

### Concurrent search

The project also includes a concurrent search implementation using a worker pool:

```bash
go run ./cmd/issuelite searchc \
  -q parser \
  -workers 4 \
  -timeout 2s
```

### View statistics

```bash
go run ./cmd/issuelite stats
```

## Testing

Run the complete test suite:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race ./...
```

The race-enabled run is particularly relevant to this project because the tracker uses shared state protected by `sync.RWMutex`.

## Example Workflow

```bash
$ go run ./cmd/issuelite add \
    -title "Learn goroutines" \
    -desc "Practice goroutines and channels" \
    -priority 5 \
    -tags go,concurrency

created task:
ID: 1
Title: Learn goroutines
Description: Practice goroutines and channels
Status: open
Priority: 5
Tags: [go concurrency]
---
```

Then:

```bash
$ go run ./cmd/issuelite close -id 1
```

And:

```bash
$ go run ./cmd/issuelite stats

open: 0
closed: 1
```

Tasks are persisted in `tasks.json`, so they remain available after restarting the program.

## Related Book

The project was inspired by:

> *The Go Programming Language*
> Alan A. A. Donovan & Brian W. Kernighan

The implementation focuses primarily on the practical, interview-relevant material from Chapters 1, 2, 4, 5, 6, 7, 8, 9, 10, and 11.

## License

MIT
