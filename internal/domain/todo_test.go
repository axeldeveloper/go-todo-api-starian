package domain_test

import (
	"testing"
	"time"

	"github.com/axeldeveloper/go-api-todo-starian/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// test Model or Domain
func TestNewTodo_Success(t *testing.T) {
	date := time.Date(2025, 10, 20, 0, 0, 0, 0, time.UTC)

	todo, err := domain.NewTodo("Task A", "description", date, nil)

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, todo.ID)
	assert.Equal(t, "Task A", todo.Title)
	assert.Equal(t, "description", todo.Description)
	assert.Equal(t, date, todo.Date)
	assert.False(t, todo.Done)
	assert.Nil(t, todo.DependsOnID)
	assert.False(t, todo.CreatedAt.IsZero())
	assert.False(t, todo.UpdatedAt.IsZero())
}

// test with dependencies
func TestNewTodo_WithDependency(t *testing.T) {
	parentID := uuid.New()
	date := time.Date(2025, 10, 21, 0, 0, 0, 0, time.UTC)

	todo, err := domain.NewTodo("Task B", "", date, &parentID)

	require.NoError(t, err)
	require.NotNil(t, todo.DependsOnID)
	assert.Equal(t, parentID, *todo.DependsOnID)
}

// test empty title
func TestNewTodo_EmptyTitle_ReturnsError(t *testing.T) {
	date := time.Date(2025, 10, 20, 0, 0, 0, 0, time.UTC)

	_, err := domain.NewTodo("", "description", date, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "title cannot be empty")
}

// test title long
func TestNewTodo_TitleTooLong_ReturnsError(t *testing.T) {
	longTitle := string(make([]byte, 256))
	date := time.Date(2025, 10, 20, 0, 0, 0, 0, time.UTC)

	_, err := domain.NewTodo(longTitle, "", date, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "title cannot exceed 255 characters")
}

// test zero data
func TestNewTodo_ZeroDate_ReturnsError(t *testing.T) {
	_, err := domain.NewTodo("Task A", "", time.Time{}, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "date cannot be zero")
}

// test data delta
func TestTodo_UpdateDate_ReturnsDelta(t *testing.T) {
	original := time.Date(2025, 10, 20, 0, 0, 0, 0, time.UTC)
	todo, _ := domain.NewTodo("Task A", "", original, nil)

	newDate := time.Date(2025, 10, 25, 0, 0, 0, 0, time.UTC)
	delta := todo.UpdateDate(newDate)

	assert.Equal(t, 5*24*time.Hour, delta)
	assert.Equal(t, newDate, todo.Date)
}

// test shift date
func TestTodo_ShiftDate_AppliesDelta(t *testing.T) {
	original := time.Date(2025, 10, 21, 0, 0, 0, 0, time.UTC)
	todo, _ := domain.NewTodo("Task B", "", original, nil)

	todo.ShiftDate(5 * 24 * time.Hour)

	expected := time.Date(2025, 10, 26, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, expected, todo.Date)
}

// test update title empty error
func TestTodo_UpdateTitle_EmptyTitle_ReturnsError(t *testing.T) {
	todo, _ := domain.NewTodo("Task A", "", time.Now(), nil)

	err := todo.UpdateTitle("")

	assert.Error(t, err)
}

// test update title empty success
func TestTodo_UpdateTitle_Success(t *testing.T) {
	todo, _ := domain.NewTodo("Task A", "", time.Now(), nil)

	err := todo.UpdateTitle("Task A Updated")

	require.NoError(t, err)
	assert.Equal(t, "Task A Updated", todo.Title)
}

func TestTodo_MarkDone(t *testing.T) {
	todo, _ := domain.NewTodo("Task A", "", time.Now(), nil)

	todo.MarkDone()

	assert.True(t, todo.Done)
}

func TestTodo_MarkUndone(t *testing.T) {
	todo, _ := domain.NewTodo("Task A", "", time.Now(), nil)
	todo.MarkDone()

	todo.MarkUndone()

	assert.False(t, todo.Done)
}

func TestTodo_HasDependents_ReturnsFalse_WhenNoDependents(t *testing.T) {
	todo, _ := domain.NewTodo("Task A", "", time.Now(), nil)

	assert.False(t, todo.HasDependents())
}

func TestTodo_HasDependents_ReturnsTrue_WhenHasDependents(t *testing.T) {
	todo, _ := domain.NewTodo("Task A", "", time.Now(), nil)
	dependent, _ := domain.NewTodo("Task B", "", time.Now(), &todo.ID)
	todo.Dependents = []*domain.Todo{dependent}

	assert.True(t, todo.HasDependents())
}

func TestTodo_SetDependency(t *testing.T) {
	todo, _ := domain.NewTodo("Task A", "", time.Now(), nil)
	parentID := uuid.New()

	todo.SetDependency(&parentID)

	require.NotNil(t, todo.DependsOnID)
	assert.Equal(t, parentID, *todo.DependsOnID)
}
