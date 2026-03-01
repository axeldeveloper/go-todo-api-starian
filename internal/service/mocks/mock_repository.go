package mocks

import (
	"context"

	"github.com/axeldeveloper/go-api-todo-starian/internal/domain"
	"github.com/stretchr/testify/mock"
)

// MockTodoRepository is a testify mock
// implementation of domain.TodoRepository.
type MockTodoRepository struct {
	mock.Mock
}

func (m *MockTodoRepository) Create(ctx context.Context, todo *domain.Todo) error {
	args := m.Called(ctx, todo)
	return args.Error(0)
}

func (m *MockTodoRepository) GetByID(ctx context.Context, id domain.TodoID) (*domain.Todo, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Todo), args.Error(1)
}

func (m *MockTodoRepository) GetAll(ctx context.Context) ([]*domain.Todo, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Todo), args.Error(1)
}

func (m *MockTodoRepository) GetDependents(ctx context.Context, id domain.TodoID) ([]*domain.Todo, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Todo), args.Error(1)
}

func (m *MockTodoRepository) Update(ctx context.Context, todo *domain.Todo) error {
	args := m.Called(ctx, todo)
	return args.Error(0)
}

func (m *MockTodoRepository) UpdateMany(ctx context.Context, todos []*domain.Todo) error {
	args := m.Called(ctx, todos)
	return args.Error(0)
}

func (m *MockTodoRepository) Delete(ctx context.Context, id domain.TodoID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTodoRepository) ExistsByID(ctx context.Context, id domain.TodoID) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}
