package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

var bin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "tasktracker")
	if err != nil {
		log.Fatal(err)
	}

	bin = filepath.Join(dir, "tasktracker")

	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		log.Fatalf("build: %v\n%s", err, out)
	}

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func run(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func mustRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := run(t, dir, args...)
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return out
}

func mustFail(t *testing.T, dir string, args ...string) {
	t.Helper()
	out, err := run(t, dir, args...)
	if err == nil {
		t.Errorf("%v: want non-zero exit, got success:\n%s", args, out)
	}
	if strings.Contains(out, "panic:") {
		t.Errorf("%v: panicked:\n%s", args, out)
	}
	if strings.TrimSpace(out) == "" {
		t.Errorf("%v: no error message printed", args)
	}
}

var addedID = regexp.MustCompile(`Task added successfully \(ID: (\d+)\)`)

func add(t *testing.T, dir, description string) string {
	t.Helper()
	out := mustRun(t, dir, "add", description)
	m := addedID.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("add output = %q, want \"Task added successfully (ID: N)\"", out)
	}
	return m[1]
}

// The spec fixes neither the file name nor its top-level shape, so accept any
// single *.json holding the tasks as a top-level array or as an array field.
func readTasks(t *testing.T, dir string) []map[string]any {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	if len(files) != 1 {
		t.Fatalf("want exactly one JSON file in the working directory, found %v", files)
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("%s is not valid JSON: %v\n%s", files[0], err, raw)
	}

	list, ok := doc.([]any)
	if !ok {
		obj, _ := doc.(map[string]any)
		for _, v := range obj {
			if l, isList := v.([]any); isList {
				list = l
			}
		}
	}

	tasks := make([]map[string]any, 0, len(list))
	for _, item := range list {
		task, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("task is not a JSON object: %v", item)
		}
		tasks = append(tasks, task)
	}
	return tasks
}

func findTask(t *testing.T, dir, id string) map[string]any {
	t.Helper()
	for _, task := range readTasks(t, dir) {
		if fmt.Sprint(task["id"]) == id {
			return task
		}
	}
	t.Fatalf("task %s not found in the JSON file", id)
	return nil
}

func timestamp(t *testing.T, task map[string]any, key string) time.Time {
	t.Helper()
	s, ok := task[key].(string)
	if !ok {
		t.Fatalf("%s = %v, want a timestamp", key, task[key])
	}
	ts, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("%s = %q is not a valid timestamp: %v", key, s, err)
	}
	return ts
}

func TestAddCreatesFileAndReportsID(t *testing.T) {
	dir := t.TempDir()

	out := mustRun(t, dir, "add", "Buy groceries")

	if got, want := strings.TrimSpace(out), "Task added successfully (ID: 1)"; got != want {
		t.Errorf("add output = %q, want %q", got, want)
	}
	if tasks := readTasks(t, dir); len(tasks) != 1 {
		t.Errorf("JSON file has %d tasks, want 1", len(tasks))
	}
}

func TestAddStoresAllProperties(t *testing.T) {
	dir := t.TempDir()
	before := time.Now().Add(-time.Minute)

	id := add(t, dir, "Buy groceries")
	task := findTask(t, dir, id)

	for _, key := range []string{"id", "description", "status", "createdAt", "updatedAt"} {
		if _, ok := task[key]; !ok {
			t.Errorf("task is missing property %q: %v", key, task)
		}
	}
	if task["description"] != "Buy groceries" {
		t.Errorf("description = %v, want %q", task["description"], "Buy groceries")
	}
	if task["status"] != "todo" {
		t.Errorf("status = %v, want %q", task["status"], "todo")
	}
	if created := timestamp(t, task, "createdAt"); created.Before(before) {
		t.Errorf("createdAt = %v, want the time of creation", created)
	}
}

func TestIDsAreUnique(t *testing.T) {
	dir := t.TempDir()

	add(t, dir, "one")
	second := add(t, dir, "two")
	add(t, dir, "three")
	mustRun(t, dir, "delete", second)
	add(t, dir, "four")

	seen := map[string]bool{}
	for _, task := range readTasks(t, dir) {
		id := fmt.Sprint(task["id"])
		if seen[id] {
			t.Errorf("duplicate id %s after delete and add", id)
		}
		seen[id] = true
	}
	if len(seen) != 3 {
		t.Errorf("got %d tasks, want 3", len(seen))
	}
}

func TestUpdate(t *testing.T) {
	dir := t.TempDir()
	id := add(t, dir, "Buy groceries")
	other := add(t, dir, "Untouched")

	mustRun(t, dir, "update", id, "Buy groceries and cook dinner")

	task := findTask(t, dir, id)
	if got, want := task["description"], "Buy groceries and cook dinner"; got != want {
		t.Errorf("description = %v, want %q", got, want)
	}
	if task["status"] != "todo" {
		t.Errorf("status = %v, update must not change it", task["status"])
	}
	if created, updated := timestamp(t, task, "createdAt"), timestamp(t, task, "updatedAt"); updated.Before(created) {
		t.Errorf("updatedAt %v is before createdAt %v", updated, created)
	}
	if got := findTask(t, dir, other)["description"]; got != "Untouched" {
		t.Errorf("other task description = %v, want it unchanged", got)
	}
}

func TestDelete(t *testing.T) {
	dir := t.TempDir()
	first := add(t, dir, "first")
	second := add(t, dir, "second")

	mustRun(t, dir, "delete", first)

	tasks := readTasks(t, dir)
	if len(tasks) != 1 || fmt.Sprint(tasks[0]["id"]) != second {
		t.Errorf("after delete got %v, want only task %s", tasks, second)
	}
	if out := mustRun(t, dir, "list"); strings.Contains(out, "first") {
		t.Errorf("deleted task still listed:\n%s", out)
	}
}

func TestMark(t *testing.T) {
	tests := []struct {
		command string
		status  string
	}{
		{"mark-in-progress", "in-progress"},
		{"mark-done", "done"},
	}
	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			dir := t.TempDir()
			id := add(t, dir, "Buy groceries")
			other := add(t, dir, "Untouched")

			mustRun(t, dir, tt.command, id)

			task := findTask(t, dir, id)
			if task["status"] != tt.status {
				t.Errorf("status = %v, want %q", task["status"], tt.status)
			}
			if created, updated := timestamp(t, task, "createdAt"), timestamp(t, task, "updatedAt"); updated.Before(created) {
				t.Errorf("updatedAt %v is before createdAt %v", updated, created)
			}
			if got := findTask(t, dir, other)["status"]; got != "todo" {
				t.Errorf("other task status = %v, want it unchanged", got)
			}
		})
	}
}

func TestMarkDoneAfterInProgress(t *testing.T) {
	dir := t.TempDir()
	id := add(t, dir, "Buy groceries")

	mustRun(t, dir, "mark-in-progress", id)
	mustRun(t, dir, "mark-done", id)

	if got := findTask(t, dir, id)["status"]; got != "done" {
		t.Errorf("status = %v, want %q", got, "done")
	}
}

func TestListWithoutFile(t *testing.T) {
	dir := t.TempDir()

	out, err := run(t, dir, "list")

	if err != nil {
		t.Errorf("list with no JSON file: %v\n%s", err, out)
	}
	if strings.Contains(out, "panic:") {
		t.Errorf("list panicked:\n%s", out)
	}
}

func TestList(t *testing.T) {
	dir := t.TempDir()
	add(t, dir, "alpha")
	doing := add(t, dir, "bravo")
	finished := add(t, dir, "charlie")
	mustRun(t, dir, "mark-in-progress", doing)
	mustRun(t, dir, "mark-done", finished)

	tests := []struct {
		name string
		args []string
		want []string
		not  []string
	}{
		{"all", []string{"list"}, []string{"alpha", "bravo", "charlie"}, nil},
		{"todo", []string{"list", "todo"}, []string{"alpha"}, []string{"bravo", "charlie"}},
		{"in-progress", []string{"list", "in-progress"}, []string{"bravo"}, []string{"alpha", "charlie"}},
		{"done", []string{"list", "done"}, []string{"charlie"}, []string{"alpha", "bravo"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := mustRun(t, dir, tt.args...)
			for _, description := range tt.want {
				if !strings.Contains(out, description) {
					t.Errorf("%v: missing %q in:\n%s", tt.args, description, out)
				}
			}
			for _, description := range tt.not {
				if strings.Contains(out, description) {
					t.Errorf("%v: unexpected %q in:\n%s", tt.args, description, out)
				}
			}
		})
	}
}

func TestInvalidUsage(t *testing.T) {
	dir := t.TempDir()
	id := add(t, dir, "Buy groceries")
	missing := strconv.Itoa(999)

	tests := []struct {
		name string
		args []string
	}{
		{"no command", nil},
		{"unknown command", []string{"frobnicate"}},
		{"add without description", []string{"add"}},
		{"update without arguments", []string{"update"}},
		{"update without description", []string{"update", id}},
		{"update with non-numeric id", []string{"update", "abc", "x"}},
		{"update missing task", []string{"update", missing, "x"}},
		{"delete without id", []string{"delete"}},
		{"delete with non-numeric id", []string{"delete", "abc"}},
		{"delete missing task", []string{"delete", missing}},
		{"mark-in-progress without id", []string{"mark-in-progress"}},
		{"mark-in-progress missing task", []string{"mark-in-progress", missing}},
		{"mark-done without id", []string{"mark-done"}},
		{"mark-done missing task", []string{"mark-done", missing}},
		{"list with unknown status", []string{"list", "bogus"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustFail(t, dir, tt.args...)
		})
	}

	tasks := readTasks(t, dir)
	if len(tasks) != 1 || tasks[0]["description"] != "Buy groceries" || tasks[0]["status"] != "todo" {
		t.Errorf("failed commands changed the stored tasks: %v", tasks)
	}
}

func TestCorruptFile(t *testing.T) {
	dir := t.TempDir()
	add(t, dir, "Buy groceries")
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	if len(files) != 1 {
		t.Fatalf("want exactly one JSON file, found %v", files)
	}
	if err := os.WriteFile(files[0], []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	mustFail(t, dir, "list")
	mustFail(t, dir, "add", "another")

	if raw, _ := os.ReadFile(files[0]); string(raw) != "{not json" {
		t.Errorf("corrupt file was overwritten with:\n%s", raw)
	}
}
