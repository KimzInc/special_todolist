// Command api wires the pieces together and starts the HTTP server.
// It contains no business logic.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/KimzInc/special_todolist.git/internal/api"
	"github.com/KimzInc/special_todolist.git/internal/store/memory"
	"github.com/KimzInc/special_todolist.git/internal/store/postgres"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run holds the real startup logic. Keeping it out of main means deferred
// calls (like closing the database pool) actually run, because log.Fatal
// exits immediately and skips defers.
func run() error {
	ctx := context.Background()

	// DATABASE_URL set -> PostgreSQL, otherwise the in-memory store.
	// Assigning to api.TaskStore is also the compile-time check that each
	// store has every method the handlers need.
	var store api.TaskStore = memory.New()
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		pg, err := postgres.New(ctx, dsn)
		if err != nil {
			return fmt.Errorf("connect to postgres: %w", err)
		}
		defer pg.Close()
		store = pg
		log.Println("using PostgreSQL store")
	} else {
		log.Println("using in-memory store")
	}

	router := gin.Default()
	api.New(store).RegisterRoutes(router)

	addr := "localhost:8080"
	if v := os.Getenv("ADDR"); v != "" {
		addr = v
	}
	return router.Run(addr)
}
