install modules using go mod tidy

### post a task

curl http://localhost:8080/tasks \
--include \
--header "Content-Type: application/json" \
--request "POST" \
--data '{"task_id": "4", "title": "Chapter 8", "description": "Read Chapter 8 about generics", "is_completed": false}'

Concurrency: Gin handles requests in separate goroutines, so concurrent POSTs to a shared slice is a data race. For the in-memory stage, guard it with a sync.Mutex:

---

docker compose up -d
docker compose exec db psql -U todo -d todo -c '\d tasks' # check the table

go get github.com/jackc/pgx/v5
go mod tidy

export DATABASE_URL='postgres://todo:todo_dev_password@localhost:5433/todo'
go run -race . # log says "using PostgreSQL store"

---

# create (the server fills in id, status and timestamps)

curl -s localhost:8080/tasks -H 'Content-Type: application/json' \
 -d '{"title":"Write report","description":"Q4 summary","due_at":"2026-12-05T17:00:00+03:00"}'

# grab an id

curl -s localhost:8080/tasks

# half done, then complete (replace <id>)

curl -s -X PATCH localhost:8080/tasks/<id>/progress -H 'Content-Type: application/json' \
 -d '{"status":"in_progress","percent_complete":50}'
curl -s -X PATCH localhost:8080/tasks/<id>/progress -H 'Content-Type: application/json' \
 -d '{"status":"done"}'

# should be 400

curl -s -X PATCH localhost:8080/tasks/<id>/progress -H 'Content-Type: application/json' \
 -d '{"status":"in_progress","percent_complete":100}'

# should be 404, not 500

## curl -s localhost:8080/tasks/abc

## Check that started_at and completed_at are set as expected.

docker compose exec db psql -U todo -d todo -c 'select title,status,percent_complete,started_at,completed_at from tasks'

## Structure

todo/
├── cmd/
│ └── api/
│ └── main.go # wiring only: build the store, build the handler, start the server
├── internal/
│ ├── task/
│ │ └── task.go # domain: Task, Status, NewTask, SetProgress, ErrNotFound/ErrInvalid
│ ├── api/
│ │ └── handler.go # Gin handlers, routes, respondError, request DTOs, TaskStore interface
│ └── store/
│ ├── memory/
│ │ └── memory.go # in-memory implementation
│ └── postgres/
│ └── postgres.go # PostgreSQL implementation
├── migrations/
│ ├── 001_create_tasks.sql
│ └── 002_seed_tasks.sql
├── docker-compose.yml
├── .env.example # DATABASE_URL=... (committed; the real .env is not)
├── .gitignore # .env, binaries
├── go.mod
└── go.sum

gofmt -w .
go mod tidy
go build ./...
set -a; source .env; set +a # Go doesn't read .env itself; this exports it to your shell
go run -race ./cmd/api

# migrations issue

# 1. Is the compose file next to the migrations folder, with both files in it?

ls -la migrations/

# 2. Did the container actually see them?

docker compose exec db ls -la /docker-entrypoint-initdb.d

# 3. Did Postgres run them? Look for "running /docker-entrypoint-initdb.d/..." lines

docker compose logs db | grep -iE "initdb.d|skipping initialization|CREATE TABLE|ERROR"

docker compose down -v
chmod 644 migrations/\*.sql
docker compose up -d --wait

# Delete

curl -i -X DELETE localhost:8080/tasks/<id> # 204
curl -i localhost:8080/tasks/<id> # 404
curl -i -X DELETE localhost:8080/tasks/<id> # 404 again
curl -i -X DELETE localhost:8080/tasks/abc # 404, not 500
