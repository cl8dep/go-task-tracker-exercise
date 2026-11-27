package db

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"tasktracker/internal/db/entities"
	"time"
)

var ErrNotFound = errors.New("task not found")

type DbData struct {
	LastId int             `json:"lastId"`
	Tasks  []entities.Task `json:"tasks"`
}

type Db struct {
	path string
	data DbData
}

func (db *Db) FindById(id int) (*entities.Task, error) {
	for i := range db.data.Tasks {
		if db.data.Tasks[i].Id == id {
			return &db.data.Tasks[i], nil
		}
	}
	return nil, ErrNotFound
}

func (db Db) Add(t *entities.Task) error {
	db.data.LastId++
	t.Id = db.data.LastId
	t.CreatedAt = time.Now()
	db.data.Tasks = append(db.data.Tasks, *t)
	return db.save()
}

func (db *Db) Update(id int, description string) error {
	task, err := db.FindById(id)
	if err != nil {
		return err
	}
	now := time.Now()
	task.Description = description
	task.UpdatedAt = &now
	return db.save()
}

func (db *Db) UpdateStatus(id int, status entities.TaskStatus) error {
	task, err := db.FindById(id)
	if err != nil {
		return err
	}
	now := time.Now()
	task.Status = status
	task.UpdatedAt = &now
	return db.save()
}

func (db Db) Delete(id int) error {
	for i, t := range db.data.Tasks {
		if t.Id == id {
			db.data.Tasks = append(db.data.Tasks[:i], db.data.Tasks[i+1:]...)
			return db.save()
		}
	}
	return ErrNotFound
}

func (db Db) List() []entities.Task {
	return db.data.Tasks
}

func Open(path string) (*Db, error) {
	db := &Db{path: path}

	data, err := os.ReadFile(path)

	if errors.Is(err, os.ErrNotExist) {
		return db, nil
	}
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(data, &db.data); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return db, nil
}

func (db *Db) save() error {
	data, err := json.MarshalIndent(db.data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(db.path, data, 0o644)
}
