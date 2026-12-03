// Package task is the domain: What a task is and the rules that keep it
// consistent. It imports nothing from the rest of the project

package task

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Status is where a task is in its life cycle.
type Status string

const (
	StatusNotStarted Status = "not_started"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

// Valid reports whether s is one of the known statuses.
func (s Status) Valid() bool {
	switch s {
	case StatusNotStarted, StatusInProgress, StatusDone:
		return true
	}
	return false
}

// Task represents data about a task.
type Task struct {
	TaskID          string     `json:"task_id"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Status          Status     `json:"status"`
	PercentComplete int        `json:"percent_complete"`
	DueAt           *time.Time `json:"due_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	StartedAt       *time.Time `json:"started_at"`
	CompletedAt     *time.Time `json:"completed_at"`
}

// NewTask is the input for creating a task. The ID, status and timestamps
// are set by the server, never supplied by the caller.

type NewTask struct {
	Title       string
	Description string
	DueAt       *time.Time
}

// Sentinel errors. Every store implementation returns these, so the
// handlers never need to know whether the data lives in memory or Postgres

var (
	ErrNotFound = errors.New("task not found")
	ErrInvalid  = errors.New("invalid input")
)

// Validate checks a NewTask before it is stored.
func (n NewTask) Validate() error {
	if strings.TrimSpace(n.Title) == "" {
		return fmt.Errorf("%w: title is required", ErrInvalid)
	}
	return nil
}

// SetProgress applies a status/percent change and keeps the timestamps
// consistent. It validates first and only then mutates, so a failed call
// leaves the task untouched.
//
//	not_started -> percent forced to 0, started_at and completed_at cleared
//	in_progress -> percent must be 1-99, started_at set once, completed_at cleared
//	done        -> percent forced to 100, completed_at set once

func (t *Task) SetProgress(s Status, percent int, now time.Time) error {
	if !s.Valid() {
		return fmt.Errorf("%w: unknown status %q", ErrInvalid, s)
	}

	switch s {
	case StatusNotStarted:
		percent = 0
	case StatusDone:
		percent = 100
	case StatusInProgress:
		if percent < 1 || percent > 99 {
			return fmt.Errorf("%w: percent_complete must be between 1 and 99 when status is in_progress", ErrInvalid)
		}
	}

	switch s {
	case StatusNotStarted:
		t.StartedAt, t.CompletedAt = nil, nil
	case StatusInProgress:
		if t.StartedAt == nil {
			t.StartedAt = &now
		}
		t.CompletedAt = nil
	case StatusDone:
		if t.StartedAt == nil {
			t.StartedAt = &now
		}
		if t.CompletedAt == nil {
			t.CompletedAt = &now
		}
	}

	t.Status = s
	t.PercentComplete = percent
	t.UpdatedAt = now
	return nil

}
