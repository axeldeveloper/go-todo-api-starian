package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a todo item is not found.
var ErrNotFound = errors.New("todo item not found")

// ErrCircularDependency is returned when a circular dependency is detected.
var ErrCircularDependency = errors.New("circular dependency detected")

// ErrCannotDeleteWithDependents is returned when attempting to delete an item that has dependents.
var ErrCannotDeleteWithDependents = errors.New("cannot delete item with dependent todos")

// TodoID is a strongly typed identifier for Todo items.
type TodoID = uuid.UUID

// Todo represents a task in the TODO list domain.
type Todo struct {
	ID          TodoID
	Title       string
	Description string
	Date        time.Time
	Done        bool
	DependsOnID *TodoID
	DependsOn   *Todo
	Dependents  []*Todo
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewTodo creates a new Todo item with a generated ID.
func NewTodo(title, description string, date time.Time, dependsOnID *TodoID) (*Todo, error) {
	if err := validateTitle(title); err != nil {
		return nil, err
	}
	if err := validateDate(date); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &Todo{
		ID:          uuid.New(),
		Title:       title,
		Description: description,
		Date:        date.UTC(),
		Done:        false,
		DependsOnID: dependsOnID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// UpdateTitle updates the title of the todo item.
func (t *Todo) UpdateTitle(title string) error {
	if err := validateTitle(title); err != nil {
		return err
	}
	t.Title = title
	t.UpdatedAt = time.Now().UTC()
	return nil
}

// UpdateDescription updates the description of the todo item.
func (t *Todo) UpdateDescription(description string) {
	t.Description = description
	t.UpdatedAt = time.Now().UTC()
}

// UpdateDate updates the date and returns the date delta to propagate to dependents.
func (t *Todo) UpdateDate(newDate time.Time) time.Duration {
	delta := newDate.UTC().Sub(t.Date)
	t.Date = newDate.UTC()
	t.UpdatedAt = time.Now().UTC()
	return delta
}

// ShiftDate shifts the date by a given duration (used for cascading updates).
func (t *Todo) ShiftDate(delta time.Duration) {
	t.Date = t.Date.Add(delta)
	t.UpdatedAt = time.Now().UTC()
}

// MarkDone marks the item as completed.
func (t *Todo) MarkDone() {
	t.Done = true
	t.UpdatedAt = time.Now().UTC()
}

// MarkUndone marks the item as not completed.
func (t *Todo) MarkUndone() {
	t.Done = false
	t.UpdatedAt = time.Now().UTC()
}

// SetDependency sets the dependency for this item.
func (t *Todo) SetDependency(dependsOnID *TodoID) {
	t.DependsOnID = dependsOnID
	t.UpdatedAt = time.Now().UTC()
}

// HasDependents returns true if this item has dependent items.
func (t *Todo) HasDependents() bool {
	return len(t.Dependents) > 0
}

func validateTitle(title string) error {
	if title == "" {
		return errors.New("title cannot be empty")
	}
	if len(title) > 255 {
		return errors.New("title cannot exceed 255 characters")
	}
	return nil
}

func validateDate(date time.Time) error {
	if date.IsZero() {
		return errors.New("date cannot be zero")
	}
	return nil
}
