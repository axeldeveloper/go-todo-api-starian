package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/axeldeveloper/go-api-todo-starian/internal/domain"
	"github.com/axeldeveloper/go-api-todo-starian/internal/dto"
	"github.com/axeldeveloper/go-api-todo-starian/internal/service"
	"github.com/axeldeveloper/go-api-todo-starian/internal/service/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var ctx = context.Background()

func makeTodo(title string, date time.Time, dependsOnID *domain.TodoID) *domain.Todo {
	todo, _ := domain.NewTodo(title, "", date, dependsOnID)
	return todo
}

// TEST Create
func TestCreate_Success_NoDependency(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	repo.On("Create", ctx, mock.AnythingOfType("*domain.Todo")).Return(nil)

	input := dto.CreateTodoInput{
		Title: "Task A",
		Date:  time.Now(),
	}
	todo, err := svc.Create(ctx, input)

	require.NoError(t, err)
	assert.Equal(t, "Task A", todo.Title)
	repo.AssertExpectations(t)
}

func TestCreate_WithDependency_DependencyExists(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	parentID := uuid.New()
	repo.On("ExistsByID", ctx, parentID).Return(true, nil)
	repo.On("Create", ctx, mock.AnythingOfType("*domain.Todo")).Return(nil)

	input := dto.CreateTodoInput{
		Title:       "Task B",
		Date:        time.Now(),
		DependsOnID: &parentID,
	}
	todo, err := svc.Create(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, todo.DependsOnID)
	assert.Equal(t, parentID, *todo.DependsOnID)
	repo.AssertExpectations(t)
}

func TestCreate_WithDependency_DependencyNotFound(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	parentID := uuid.New()
	repo.On("ExistsByID", ctx, parentID).Return(false, nil)

	input := dto.CreateTodoInput{
		Title:       "Task B",
		Date:        time.Now(),
		DependsOnID: &parentID,
	}
	_, err := svc.Create(ctx, input)

	assert.ErrorIs(t, err, domain.ErrNotFound)
	repo.AssertExpectations(t)
}

func TestCreate_EmptyTitle_ReturnsValidationError(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	input := dto.CreateTodoInput{Title: "", Date: time.Now()}
	_, err := svc.Create(ctx, input)

	assert.Error(t, err)
	repo.AssertNotCalled(t, "Create")
}

//  TEST Update Date Cascade

func TestUpdate_DateChange_CascadesToDependents(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	taskADate := time.Date(2025, 10, 20, 0, 0, 0, 0, time.UTC)
	taskBDate := time.Date(2025, 10, 21, 0, 0, 0, 0, time.UTC)

	taskA := makeTodo("Task A", taskADate, nil)
	taskB := makeTodo("Task B", taskBDate, &taskA.ID)

	newDate := time.Date(2025, 10, 25, 0, 0, 0, 0, time.UTC)

	repo.On("GetByID", ctx, taskA.ID).Return(taskA, nil)
	repo.On("Update", ctx, taskA).Return(nil)
	// First cascade level
	repo.On("GetDependents", ctx, taskA.ID).Return([]*domain.Todo{taskB}, nil)
	repo.On("UpdateMany", ctx, mock.AnythingOfType("[]*domain.Todo")).Return(nil)
	// Second cascade level (Task B has no dependents)
	repo.On("GetDependents", ctx, taskB.ID).Return([]*domain.Todo{}, nil)

	input := dto.UpdateTodoInput{ID: taskA.ID, Date: &newDate}
	_, err := svc.Update(ctx, input)

	require.NoError(t, err)
	assert.Equal(t, newDate, taskA.Date)
	// Task B should have shifted by +5 days: 21 -> 26
	expectedB := time.Date(2025, 10, 26, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, expectedB, taskB.Date)
	repo.AssertExpectations(t)
}

func TestUpdate_DateChange_CascadesRecursively(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	taskADate := time.Date(2025, 10, 20, 0, 0, 0, 0, time.UTC)
	taskBDate := time.Date(2025, 10, 21, 0, 0, 0, 0, time.UTC)
	taskCDate := time.Date(2025, 10, 22, 0, 0, 0, 0, time.UTC)

	taskA := makeTodo("Task A", taskADate, nil)
	taskB := makeTodo("Task B", taskBDate, &taskA.ID)
	taskC := makeTodo("Task C", taskCDate, &taskB.ID)

	newDate := time.Date(2025, 10, 25, 0, 0, 0, 0, time.UTC)

	repo.On("GetByID", ctx, taskA.ID).Return(taskA, nil)
	repo.On("Update", ctx, taskA).Return(nil)
	repo.On("GetDependents", ctx, taskA.ID).Return([]*domain.Todo{taskB}, nil)
	repo.On("UpdateMany", ctx, mock.AnythingOfType("[]*domain.Todo")).Return(nil)
	repo.On("GetDependents", ctx, taskB.ID).Return([]*domain.Todo{taskC}, nil)
	repo.On("GetDependents", ctx, taskC.ID).Return([]*domain.Todo{}, nil)

	input := dto.UpdateTodoInput{ID: taskA.ID, Date: &newDate}
	_, err := svc.Update(ctx, input)

	require.NoError(t, err)
	expectedC := time.Date(2025, 10, 27, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, expectedC, taskC.Date)
	repo.AssertExpectations(t)
}

func TestUpdate_NoDateChange_NoCascade(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	taskA := makeTodo("Task A", time.Now(), nil)
	newTitle := "Updated Title"

	repo.On("GetByID", ctx, taskA.ID).Return(taskA, nil)
	repo.On("Update", ctx, taskA).Return(nil)

	input := dto.UpdateTodoInput{ID: taskA.ID, Title: &newTitle}
	_, err := svc.Update(ctx, input)

	require.NoError(t, err)
	assert.Equal(t, "Updated Title", taskA.Title)
	repo.AssertNotCalled(t, "GetDependents")
	repo.AssertExpectations(t)
}

func TestUpdate_NotFound_ReturnsError(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	id := uuid.New()
	repo.On("GetByID", ctx, id).Return(nil, domain.ErrNotFound)

	input := dto.UpdateTodoInput{ID: id}
	_, err := svc.Update(ctx, input)

	assert.ErrorIs(t, err, domain.ErrNotFound)
}

// TEST Delete

func TestDelete_NoDepents_Succeeds(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	todo := makeTodo("Task A", time.Now(), nil)

	repo.On("GetByID", ctx, todo.ID).Return(todo, nil)
	repo.On("GetDependents", ctx, todo.ID).Return([]*domain.Todo{}, nil)
	repo.On("Delete", ctx, todo.ID).Return(nil)

	err := svc.Delete(ctx, todo.ID)

	require.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestDelete_HasDependents_ReturnsError(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	taskA := makeTodo("Task A", time.Now(), nil)
	taskB := makeTodo("Task B", time.Now(), &taskA.ID)

	repo.On("GetByID", ctx, taskA.ID).Return(taskA, nil)
	repo.On("GetDependents", ctx, taskA.ID).Return([]*domain.Todo{taskB}, nil)

	err := svc.Delete(ctx, taskA.ID)

	assert.ErrorIs(t, err, domain.ErrCannotDeleteWithDependents)
	repo.AssertNotCalled(t, "Delete")
}

func TestDelete_NotFound_ReturnsError(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	id := uuid.New()
	repo.On("GetByID", ctx, id).Return(nil, domain.ErrNotFound)

	err := svc.Delete(ctx, id)

	assert.ErrorIs(t, err, domain.ErrNotFound)
}

// TEST Circular Dependency

func TestUpdate_CircularDependency_ReturnsError(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	taskA := makeTodo("Task A", time.Now(), nil)
	taskB := makeTodo("Task B", time.Now(), &taskA.ID)

	// Trying to make Task A depend on Task B (which already depends on A)
	repo.On("GetByID", ctx, taskA.ID).Return(taskA, nil)
	repo.On("ExistsByID", ctx, taskB.ID).Return(true, nil)
	repo.On("GetByID", ctx, taskB.ID).Return(taskB, nil)

	input := dto.UpdateTodoInput{ID: taskA.ID, DependsOnID: &taskB.ID}
	_, err := svc.Update(ctx, input)

	assert.ErrorIs(t, err, domain.ErrCircularDependency)
}

// TEST GetAll

func TestGetAll_ReturnsList(t *testing.T) {
	repo := new(mocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)

	todos := []*domain.Todo{
		makeTodo("Task A", time.Now(), nil),
		makeTodo("Task B", time.Now(), nil),
	}
	repo.On("GetAll", ctx).Return(todos, nil)

	result, err := svc.GetAll(ctx)

	require.NoError(t, err)
	assert.Len(t, result, 2)
	repo.AssertExpectations(t)
}
