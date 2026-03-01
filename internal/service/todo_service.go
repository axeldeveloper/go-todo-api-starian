package service

import (
	"context"
	"fmt"
	"time"

	"github.com/axeldeveloper/go-api-todo-starian/internal/domain"
	"github.com/axeldeveloper/go-api-todo-starian/internal/dto"
	"github.com/google/uuid"
)

// TodoService encapsulates the business
// logic for managing Todo items.
type TodoService struct {
	repo domain.TodoRepository
}

// NewInstanceTodoService constructs a new TodoService with the provided repository.
func NewInstanceTodoService(repo domain.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

// Create validates input, creates a new Todo item and persists it.
func (s *TodoService) Create(ctx context.Context, input dto.CreateTodoInput) (*domain.Todo, error) {
	if input.DependsOnID != nil {
		if err := s.ensureExists(ctx, *input.DependsOnID); err != nil {
			return nil, fmt.Errorf("dependency: %w", err)
		}
	}

	todo, err := domain.NewTodo(input.Title, input.Description, input.Date, input.DependsOnID)
	if err != nil {
		return nil, fmt.Errorf("invalid todo: %w", err)
	}

	if err := s.repo.Create(ctx, todo); err != nil {
		return nil, fmt.Errorf("persist todo: %w", err)
	}

	return todo, nil
}

// GetByID retrieves a single Todo item with its dependency chain.
func (s *TodoService) GetByID(ctx context.Context, id domain.TodoID) (*domain.Todo, error) {
	todo, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	dependents, err := s.repo.GetDependents(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("fetch dependents: %w", err)
	}
	todo.Dependents = dependents

	return todo, nil
}

// GetAll retrieves all Todo items with their dependency information.
func (s *TodoService) GetAll(ctx context.Context) ([]*domain.Todo, error) {
	todos, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch todos: %w", err)
	}
	return todos, nil
}

// Update applies changes to an existing Todo and cascades date changes to dependents.
func (s *TodoService) Update(ctx context.Context, input dto.UpdateTodoInput) (*domain.Todo, error) {
	todo, err := s.repo.GetByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	if input.Title != nil {
		if err := todo.UpdateTitle(*input.Title); err != nil {
			return nil, fmt.Errorf("update title: %w", err)
		}
	}

	if input.Description != nil {
		todo.UpdateDescription(*input.Description)
	}

	if input.Done != nil {
		if *input.Done {
			todo.MarkDone()
		} else {
			todo.MarkUndone()
		}
	}

	if input.ClearDep {
		todo.SetDependency(nil)
	} else if input.DependsOnID != nil {
		if err := s.validateDependency(ctx, todo.ID, *input.DependsOnID); err != nil {
			return nil, err
		}
		todo.SetDependency(input.DependsOnID)
	}

	var dateDelta time.Duration
	if input.Date != nil {
		dateDelta = todo.UpdateDate(*input.Date)
	}

	if err := s.repo.Update(ctx, todo); err != nil {
		return nil, fmt.Errorf("persist todo: %w", err)
	}

	if dateDelta != 0 {
		if err := s.cascadeDateUpdate(ctx, todo.ID, dateDelta); err != nil {
			return nil, fmt.Errorf("cascade date update: %w", err)
		}
	}

	return todo, nil
}

// Delete removes a Todo item. Strategy: block deletion if it has dependents.
func (s *TodoService) Delete(ctx context.Context, id domain.TodoID) error {
	todo, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	dependents, err := s.repo.GetDependents(ctx, id)
	if err != nil {
		return fmt.Errorf("fetch dependents: %w", err)
	}
	todo.Dependents = dependents

	if todo.HasDependents() {
		return domain.ErrCannotDeleteWithDependents
	}

	return s.repo.Delete(ctx, id)
}

// cascadeDateUpdate recursively shifts the date of all dependent items.
func (s *TodoService) cascadeDateUpdate(ctx context.Context, parentID domain.TodoID, delta time.Duration) error {
	dependents, err := s.repo.GetDependents(ctx, parentID)
	if err != nil {
		return err
	}
	if len(dependents) == 0 {
		return nil
	}

	for _, dep := range dependents {
		dep.ShiftDate(delta)
	}

	if err := s.repo.UpdateMany(ctx, dependents); err != nil {
		return err
	}

	for _, dep := range dependents {
		if err := s.cascadeDateUpdate(ctx, dep.ID, delta); err != nil {
			return err
		}
	}

	return nil
}

// validateDependency ensures the target exists and no circular dependency is created.
func (s *TodoService) validateDependency(ctx context.Context, todoID, dependsOnID domain.TodoID) error {
	if err := s.ensureExists(ctx, dependsOnID); err != nil {
		return fmt.Errorf("dependency: %w", err)
	}

	visited := map[uuid.UUID]bool{}
	return s.detectCircle(ctx, todoID, dependsOnID, visited)
}

// detectCircle performs a DFS to detect circular dependencies.
func (s *TodoService) detectCircle(ctx context.Context, originID, currentID domain.TodoID, visited map[uuid.UUID]bool) error {
	if currentID == originID {
		return domain.ErrCircularDependency
	}
	if visited[currentID] {
		return nil
	}
	visited[currentID] = true

	current, err := s.repo.GetByID(ctx, currentID)
	if err != nil {
		return err
	}

	if current.DependsOnID != nil {
		return s.detectCircle(ctx, originID, *current.DependsOnID, visited)
	}

	return nil
}

func (s *TodoService) ensureExists(ctx context.Context, id domain.TodoID) error {
	exists, err := s.repo.ExistsByID(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return domain.ErrNotFound
	}
	return nil
}
