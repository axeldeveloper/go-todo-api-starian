package dto

import (
	"time"

	"github.com/axeldeveloper/go-api-todo-starian/internal/domain"
)

// CreateTodoInput carries the data required to create a new Todo item.
type CreateTodoInput struct {
	Title       string
	Description string
	Date        time.Time
	DependsOnID *domain.TodoID
}

// UpdateTodoInput carries the data required to update an existing Todo item.
type UpdateTodoInput struct {
	ID          domain.TodoID
	Title       *string
	Description *string
	Date        *time.Time
	Done        *bool
	DependsOnID *domain.TodoID
	ClearDep    bool // when true, removes the dependency
}
