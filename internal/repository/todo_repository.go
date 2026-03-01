package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/axeldeveloper/go-api-todo-starian/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TodoRepository is the PostgreSQL adapter for domain.TodoRepository.
type TodoRepository struct {
	pool *pgxpool.Pool
}

// NewInstanceTodoRepository creates a new TodoRepository.
func NewInstanceTodoRepository(pool *pgxpool.Pool) *TodoRepository {
	return &TodoRepository{pool: pool}
}

// Create inserts a new Todo record into the database.
func (r *TodoRepository) Create(ctx context.Context, todo *domain.Todo) error {
	query := `
		INSERT INTO todos (id, title, description, date, done, depends_on_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.pool.Exec(ctx, query,
		todo.ID,
		todo.Title,
		todo.Description,
		todo.Date,
		todo.Done,
		todo.DependsOnID,
		todo.CreatedAt,
		todo.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create todo: %w", err)
	}
	return nil
}

// GetByID retrieves a single Todo by ID, joining its dependency.
func (r *TodoRepository) GetByID(ctx context.Context, id domain.TodoID) (*domain.Todo, error) {
	query := `
		SELECT
			t.id, t.title, t.description, t.date, t.done, t.depends_on_id, t.created_at, t.updated_at,
			d.id, d.title, d.description, d.date, d.done, d.depends_on_id, d.created_at, d.updated_at
		FROM todos t
		LEFT JOIN todos d ON t.depends_on_id = d.id
		WHERE t.id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	todo, err := scanTodoWithDep(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get todo by id: %w", err)
	}
	return todo, nil
}

// GetAll retrieves all Todo items with their dependency joined.
func (r *TodoRepository) GetAll(ctx context.Context) ([]*domain.Todo, error) {
	query := `
		SELECT
			t.id, t.title, t.description, t.date, t.done, t.depends_on_id, t.created_at, t.updated_at,
			d.id, d.title, d.description, d.date, d.done, d.depends_on_id, d.created_at, d.updated_at
		FROM todos t
		LEFT JOIN todos d ON t.depends_on_id = d.id
		ORDER BY t.created_at ASC
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get all todos: %w", err)
	}
	defer rows.Close()

	return scanTodos(rows)
}

// GetDependents retrieves all Todo items that directly depend on the given ID.
func (r *TodoRepository) GetDependents(ctx context.Context, id domain.TodoID) ([]*domain.Todo, error) {
	query := `
		SELECT
			t.id, t.title, t.description, t.date, t.done, t.depends_on_id, t.created_at, t.updated_at,
			d.id, d.title, d.description, d.date, d.done, d.depends_on_id, d.created_at, d.updated_at
		FROM todos t
		LEFT JOIN todos d ON t.depends_on_id = d.id
		WHERE t.depends_on_id = $1
		ORDER BY t.date ASC
	`
	rows, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("get dependents: %w", err)
	}
	defer rows.Close()

	return scanTodos(rows)
}

// Update persists changes to an existing Todo item.
func (r *TodoRepository) Update(ctx context.Context, todo *domain.Todo) error {
	query := `
		UPDATE todos
		SET title = $2, description = $3, date = $4, done = $5, depends_on_id = $6, updated_at = $7
		WHERE id = $1
	`
	result, err := r.pool.Exec(ctx, query,
		todo.ID,
		todo.Title,
		todo.Description,
		todo.Date,
		todo.Done,
		todo.DependsOnID,
		todo.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update todo: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// UpdateMany persists changes to multiple Todo items in a single transaction.
func (r *TodoRepository) UpdateMany(ctx context.Context, todos []*domain.Todo) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	query := `
		UPDATE todos
		SET title = $2, description = $3, date = $4, done = $5, depends_on_id = $6, updated_at = $7
		WHERE id = $1
	`
	for _, todo := range todos {
		result, err := tx.Exec(ctx, query,
			todo.ID,
			todo.Title,
			todo.Description,
			todo.Date,
			todo.Done,
			todo.DependsOnID,
			todo.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("update todo %s: %w", todo.ID, err)
		}
		if result.RowsAffected() == 0 {
			return fmt.Errorf("todo %s: %w", todo.ID, domain.ErrNotFound)
		}
	}

	return tx.Commit(ctx)
}

// Delete removes a Todo item from the database.
func (r *TodoRepository) Delete(ctx context.Context, id domain.TodoID) error {
	query := `DELETE FROM todos WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// ExistsByID checks whether a Todo with the given ID exists.
func (r *TodoRepository) ExistsByID(ctx context.Context, id domain.TodoID) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM todos WHERE id = $1)`
	err := r.pool.QueryRow(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check exists: %w", err)
	}
	return exists, nil
}

type todoRow struct {
	id          uuid.UUID
	title       string
	description string
	date        time.Time
	done        bool
	dependsOnID *uuid.UUID
	createdAt   time.Time
	updatedAt   time.Time
}

func scanTodoWithDep(row pgx.Row) (*domain.Todo, error) {
	var t todoRow
	var dep todoRow
	var depID *uuid.UUID
	var depTitle, depDesc *string
	var depDate, depCreatedAt, depUpdatedAt *time.Time
	var depDone *bool
	var depDependsOnID *uuid.UUID

	err := row.Scan(
		&t.id, &t.title, &t.description, &t.date, &t.done, &t.dependsOnID, &t.createdAt, &t.updatedAt,
		&depID, &depTitle, &depDesc, &depDate, &depDone, &depDependsOnID, &depCreatedAt, &depUpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	todo := rowToTodo(t)
	if depID != nil {
		dep = todoRow{
			id:          *depID,
			title:       ptrStr(depTitle),
			description: ptrStr(depDesc),
			date:        ptrTime(depDate),
			done:        ptrBool(depDone),
			dependsOnID: depDependsOnID,
			createdAt:   ptrTime(depCreatedAt),
			updatedAt:   ptrTime(depUpdatedAt),
		}
		depTodo := rowToTodo(dep)
		todo.DependsOn = depTodo
	}

	return todo, nil
}

func scanTodos(rows pgx.Rows) ([]*domain.Todo, error) {
	var result []*domain.Todo
	for rows.Next() {
		var t todoRow
		var depID *uuid.UUID
		var depTitle, depDesc *string
		var depDate, depCreatedAt, depUpdatedAt *time.Time
		var depDone *bool
		var depDependsOnID *uuid.UUID

		err := rows.Scan(
			&t.id, &t.title, &t.description, &t.date, &t.done, &t.dependsOnID, &t.createdAt, &t.updatedAt,
			&depID, &depTitle, &depDesc, &depDate, &depDone, &depDependsOnID, &depCreatedAt, &depUpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan todo: %w", err)
		}

		todo := rowToTodo(t)
		if depID != nil {
			dep := todoRow{
				id:          *depID,
				title:       ptrStr(depTitle),
				description: ptrStr(depDesc),
				date:        ptrTime(depDate),
				done:        ptrBool(depDone),
				dependsOnID: depDependsOnID,
				createdAt:   ptrTime(depCreatedAt),
				updatedAt:   ptrTime(depUpdatedAt),
			}
			todo.DependsOn = rowToTodo(dep)
		}
		result = append(result, todo)
	}
	return result, rows.Err()
}

func rowToTodo(r todoRow) *domain.Todo {
	return &domain.Todo{
		ID:          r.id,
		Title:       r.title,
		Description: r.description,
		Date:        r.date,
		Done:        r.done,
		DependsOnID: r.dependsOnID,
		CreatedAt:   r.createdAt,
		UpdatedAt:   r.updatedAt,
	}
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func ptrTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

func ptrBool(b *bool) bool {
	if b == nil {
		return false
	}
	return *b
}
