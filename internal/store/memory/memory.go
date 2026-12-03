// Package memory is an in-memory implementation of the task store.
package memory

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/KimzInc/special_todolist.git/internal/task"
)

// Store keeps tasks in a slice. The mutex lives inside the struct, next to
// the data it guards, so no caller can forget to lock.
type Store struct {
	mu     sync.RWMutex
	tasks  []task.Task
	nextID int
}

// New returns a store pre-loaded with seed data.
func New() *Store {
	now := time.Now().UTC()
	seed := func(id, title, desc string) task.Task {
		return task.Task{
			TaskID: id, Title: title, Description: desc,
			Status: task.StatusNotStarted, CreatedAt: now, UpdatedAt: now,
		}
	}
	return &Store{
		tasks: []task.Task{
			seed("1", "Buy groceries", "Go to the market and buy all weeks groceries"),
			seed("2", "Pancakes", "Prepare pancakes using EX home baking flour"),
			seed("3", "Chapter 7 Interfaces", "Read the whole of chapter 7 of idiomatic Go interfaces"),
		},
		nextID: 4,
	}
}

// List returns a copy of all tasks, so callers can't race with later appends.
func (s *Store) List(ctx context.Context) ([]task.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]task.Task, len(s.tasks))
	copy(out, s.tasks)
	return out, nil
}

// Get returns the task with the given ID, or task.ErrNotFound.
func (s *Store) Get(ctx context.Context, id string) (task.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, t := range s.tasks {
		if t.TaskID == id {
			return t, nil
		}
	}
	return task.Task{}, task.ErrNotFound
}

// Create assigns the next ID and stores the task.
func (s *Store) Create(ctx context.Context, in task.NewTask) (task.Task, error) {
	now := time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()

	t := task.Task{
		TaskID:      strconv.Itoa(s.nextID),
		Title:       in.Title,
		Description: in.Description,
		Status:      task.StatusNotStarted,
		DueAt:       in.DueAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.nextID++
	s.tasks = append(s.tasks, t)
	return t, nil
}

// UpdateProgress finds the task and applies the rules in task.Task.SetProgress.
// The whole find-and-modify happens under one write lock.
func (s *Store) UpdateProgress(ctx context.Context, id string, status task.Status, percent int) (task.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Index into the slice: ranging with "for _, t :=" would modify a copy.
	for i := range s.tasks {
		if s.tasks[i].TaskID == id {
			if err := s.tasks[i].SetProgress(status, percent, time.Now().UTC()); err != nil {
				return task.Task{}, err
			}
			return s.tasks[i], nil
		}
	}
	return task.Task{}, task.ErrNotFound
}
