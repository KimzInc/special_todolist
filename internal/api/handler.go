// Package api is the HTTP layer: routes, handlers, request DTOs and the
// mapping from store errors to HTTP status codes.
package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/KimzInc/special_todolist.git/internal/task"
	"github.com/gin-gonic/gin"
)

// TaskStore is what the handlers need from storage. It is declared here,
// by the code that uses it, so the store packages never import api.
// Anything with these methods satisfies it.
type TaskStore interface {
	List(ctx context.Context) ([]task.Task, error)
	Get(ctx context.Context, id string) (task.Task, error)
	Create(ctx context.Context, in task.NewTask) (task.Task, error)
	UpdateProgress(ctx context.Context, id string, status task.Status, percent int) (task.Task, error)
	Delete(ctx context.Context, id string) error
}

// Handler serves the task API.
type Handler struct {
	store TaskStore
}

// New returns a Handler backed by the given store.
func New(store TaskStore) *Handler {
	return &Handler{store: store}
}

// RegisterRoutes attaches every route. It accepts gin.IRouter, which both
// *gin.Engine and a *gin.RouterGroup satisfy, so you can later mount the API
// under a prefix: h.RegisterRoutes(router.Group("/api/v1")).
func (h *Handler) RegisterRoutes(r gin.IRouter) {
	r.GET("/healthz", h.health)

	r.GET("/tasks", h.listTasks)
	r.POST("/tasks", h.createTask)
	r.GET("/tasks/:id", h.getTask)
	r.PATCH("/tasks/:id/progress", h.updateProgress)
	r.DELETE("/tasks/:id", h.deleteTask)
}

// Request DTOs: the JSON shape clients send. They are separate from the
// domain types so the API contract can change without touching the domain.

type createTaskRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DueAt       *time.Time `json:"due_at"`
}

type progressRequest struct {
	Status          task.Status `json:"status"`
	PercentComplete int         `json:"percent_complete"`
}

// respondError maps store/domain errors to HTTP responses in one place.
func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, task.ErrNotFound):
		c.IndentedJSON(http.StatusNotFound, gin.H{"error": "task not found"})
	case errors.Is(err, task.ErrInvalid):
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("%s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

// health reports that the process is up.
func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// listTasks responds with all tasks as JSON.
func (h *Handler) listTasks(c *gin.Context) {
	tasks, err := h.store.List(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.IndentedJSON(http.StatusOK, tasks)
}

// getTask responds with the task whose ID matches the id parameter.
func (h *Handler) getTask(c *gin.Context) {
	t, err := h.store.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.IndentedJSON(http.StatusOK, t)
}

// createTask creates a task from the JSON in the request body.
func (h *Handler) createTask(c *gin.Context) {
	var req createTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	in := task.NewTask{Title: req.Title, Description: req.Description, DueAt: req.DueAt}
	if err := in.Validate(); err != nil {
		respondError(c, err)
		return
	}

	t, err := h.store.Create(c.Request.Context(), in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.IndentedJSON(http.StatusCreated, t)
}

// updateProgress changes a task's status and percent complete.
func (h *Handler) updateProgress(c *gin.Context) {
	var req progressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	t, err := h.store.UpdateProgress(c.Request.Context(), c.Param("id"), req.Status, req.PercentComplete)
	if err != nil {
		respondError(c, err)
		return
	}
	c.IndentedJSON(http.StatusOK, t)
}

// deleteTask removes a task. It answers 204 No Content on success and
// 404 if the task does not exist (including a malformed id).
func (h *Handler) deleteTask(c *gin.Context) {
	if err := h.store.Delete(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
