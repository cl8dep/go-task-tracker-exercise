# Task Tracker

A command line task tracker written in Go, built as a learning exercise for the
[Task Tracker project on roadmap.sh](https://roadmap.sh/projects/task-tracker).

It uses only the Go standard library. Tasks are stored in a `db.json` file in the
directory where the command runs; the file is created on the first `add`.

## Build

```sh
go build -o task-cli ./cmd/tasktracker
```

## Usage

```sh
./task-cli add "Buy groceries"
# Task added successfully (ID: 1)

./task-cli update 1 "Buy groceries and cook dinner"
./task-cli delete 1

./task-cli mark-in-progress 1
./task-cli mark-done 1

./task-cli list
./task-cli list todo
./task-cli list in-progress
./task-cli list done
```

Each task has an `id`, a `description`, a `status` (`todo`, `in-progress` or `done`),
and the `createdAt` and `updatedAt` timestamps.

## Tests

```sh
go test ./...
```

The tests in `cmd/tasktracker` build the binary and run it against a temporary
directory, so they never touch your own `db.json`.

## Layout

- `cmd/tasktracker`: entry point and end-to-end tests.
- `internal/app`: command registration and handlers.
- `internal/cli`: small engine that declares commands and validates their arguments.
- `internal/db`: JSON file storage and the task entity.
