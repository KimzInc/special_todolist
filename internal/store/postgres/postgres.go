// Package postgres is the PostgreSQL implementation of the task store.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/KimzInc/special_todolist.git/internal/task"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store keeps tasks in PostgreSQL. pgxpool.Pool is safe for concurrent use,
// so there is no mutex here: the database does the locking.
type Store struct {
	pool *pgxpool.Pool
}

// New connects to the database and checks the connection.
func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

// Close releases all pooled connections.
func (s *Store) Close() {
	s.pool.Close()
}

// taskColumns is the column order scanTask expects. task_id is cast to text
// so it scans straight into a Go string.
const taskColumns = `task_id::text, title, description, status, percent_complete,
	due_at, created_at, updated_at, started_at, completed_at`

// rowScanner is satisfied by both pgx.Row (one row) and pgx.Rows (a cursor),
// so scanTask works for QueryRow and for loops over Query.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanTask(row rowScanner) (task.Task, error) {
	var t task.Task
	var status string
	err := row.Scan(&t.TaskID, &t.Title, &t.Description, &status, &t.PercentComplete,
		&t.DueAt, &t.CreatedAt, &t.UpdatedAt, &t.StartedAt, &t.CompletedAt)
	t.Status = task.Status(status)
	return t, err
}

// mapErr translates database errors into the domain's sentinel errors.
func mapErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return task.ErrNotFound
	}
	// 22P02 = invalid_text_representation, e.g. "abc" is not a valid uuid.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
		return task.ErrNotFound
	}
	return err
}

// List returns all tasks, oldest first.
func (s *Store) List(ctx context.Context) ([]task.Task, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+taskColumns+` FROM tasks ORDER BY created_at, task_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []task.Task{} // non-nil, so an empty table serializes as [] not null
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// Get returns one task, or task.ErrNotFound.
func (s *Store) Get(ctx context.Context, id string) (task.Task, error) {
	t, err := scanTask(s.pool.QueryRow(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE task_id = $1`, id))
	if err != nil {
		return task.Task{}, mapErr(err)
	}
	return t, nil
}

// Create inserts a task. The database generates task_id, status and
// created_at/updated_at from the column defaults, and RETURNING hands the
// finished row back in the same round trip.
func (s *Store) Create(ctx context.Context, in task.NewTask) (task.Task, error) {
	t, err := scanTask(s.pool.QueryRow(ctx,
		`INSERT INTO tasks (title, description, due_at)
		 VALUES ($1, $2, $3)
		 RETURNING `+taskColumns,
		in.Title, in.Description, in.DueAt))
	if err != nil {
		return task.Task{}, mapErr(err)
	}
	return t, nil
}

// UpdateProgress is the database version of the mutex: SELECT ... FOR UPDATE
// locks the row until the transaction ends, so two concurrent updates to the
// same task run one after the other. The business rules stay in Go
// (task.Task.SetProgress), so both stores behave identically.
func (s *Store) UpdateProgress(ctx context.Context, id string, status task.Status, percent int) (task.Task, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return task.Task{}, err
	}
	defer tx.Rollback(ctx) // no-op after a successful Commit

	t, err := scanTask(tx.QueryRow(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE task_id = $1 FOR UPDATE`, id))
	if err != nil {
		return task.Task{}, mapErr(err)
	}

	if err := t.SetProgress(status, percent, time.Now().UTC()); err != nil {
		return task.Task{}, err
	}

	_, err = tx.Exec(ctx,
		`UPDATE tasks
		    SET status = $2, percent_complete = $3,
		        started_at = $4, completed_at = $5, updated_at = $6
		  WHERE task_id = $1`,
		id, string(t.Status), t.PercentComplete, t.StartedAt, t.CompletedAt, t.UpdatedAt)
	if err != nil {
		return task.Task{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return task.Task{}, err
	}
	return t, nil
}

// Delete removes a task. RowsAffected tells us whether anything matched, so a
// missing task becomes task.ErrNotFound instead of a silent success.
func (s *Store) Delete(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM tasks WHERE task_id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return task.ErrNotFound
	}
	return nil
}
