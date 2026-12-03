// Command api wires the pieces together and starts the HTTP server.
// It contains no business logic.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/KimzInc/special_todolist.git/internal/api"
	"github.com/KimzInc/special_todolist.git/internal/store/postgres"
	"github.com/gin-contrib/cors"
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

	// Fail fast: without a database URL there is nothing to serve, and we
	// would rather stop with a clear message than silently run on something else.
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set (copy .env.example to .env, then: set -a; source .env; set +a)")
	}

	store, err := postgres.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer store.Close()
	log.Println("connected to PostgreSQL")

	router := gin.Default()
	// Passing store here is the compile-time check that *postgres.Store
	// has every method api.TaskStore requires.

	// CORS middleware to allow requests from the frontend
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:4200"},
		AllowMethods: []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type"},
		MaxAge:       12 * time.Hour,
	}))
	api.New(store).RegisterRoutes(router)

	addr := "localhost:8080"
	if v := os.Getenv("ADDR"); v != "" {
		addr = v
	}
	return router.Run(addr)
}
