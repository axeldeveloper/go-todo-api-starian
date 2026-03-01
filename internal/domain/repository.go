package domain

import "context"

// TodoRepository defines the persistence contract for Todo items.
// This is the port in the hexagonal architecture.
type TodoRepository interface {
	// Create persists a new Todo item.
	Create(ctx context.Context, todo *Todo) error

	// GetByID retrieves a Todo item by its ID, including its dependency.
	GetByID(ctx context.Context, id TodoID) (*Todo, error)

	// GetAll retrieves all Todo items with their dependencies.
	GetAll(ctx context.Context) ([]*Todo, error)

	// GetDependents retrieves all Todo items that depend on the given ID.
	GetDependents(ctx context.Context, id TodoID) ([]*Todo, error)

	// Update persists changes to an existing Todo item.
	Update(ctx context.Context, todo *Todo) error

	// UpdateMany persists changes to multiple Todo items atomically.
	UpdateMany(ctx context.Context, todos []*Todo) error

	// Delete removes a Todo item by its ID.
	Delete(ctx context.Context, id TodoID) error

	// ExistsByID checks whether a Todo item with the given ID exists.
	ExistsByID(ctx context.Context, id TodoID) (bool, error)
}
