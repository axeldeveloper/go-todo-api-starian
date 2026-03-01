package handler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/axeldeveloper/go-api-todo-starian/internal/domain"
	"github.com/axeldeveloper/go-api-todo-starian/internal/handler"
	"github.com/axeldeveloper/go-api-todo-starian/internal/service"
	svcmocks "github.com/axeldeveloper/go-api-todo-starian/internal/service/mocks"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func setupRouter(svc *service.TodoService) *gin.Engine {
	r := gin.New()
	h := handler.NewTodoHandler(svc)
	api := r.Group("/api/v1")
	h.RegisterRoutes(api)
	return r
}

func makeTodo(title string, date time.Time) *domain.Todo {
	t, _ := domain.NewTodo(title, "", date, nil)
	return t
}

// TEST POST /todos

func TestCreate_Success_Returns201(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	todo := makeTodo("Task A", time.Date(2025, 10, 20, 0, 0, 0, 0, time.UTC))
	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Todo")).Return(nil)

	body := `{"title":"Task A","date":"2025-10-20T00:00:00Z"}`
	w := dataRequest(router, http.MethodPost, "/api/v1/todos", body)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp handler.TodoResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "Task A", resp.Title)
	_ = todo
}

func TestCreate_MissingTitle_Returns400(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	body := `{"date":"2025-10-20T00:00:00Z"}`
	w := dataRequest(router, http.MethodPost, "/api/v1/todos", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreate_InvalidDate_Returns400(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	body := `{"title":"Task A","date":"not-a-date"}`
	w := dataRequest(router, http.MethodPost, "/api/v1/todos", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreate_DependencyNotFound_Returns404(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	parentID := uuid.New()
	repo.On("ExistsByID", mock.Anything, parentID).Return(false, nil)

	body := fmt.Sprintf(`{"title":"Task B","date":"2025-10-21T00:00:00Z","depends_on_id":"%s"}`, parentID)
	w := dataRequest(router, http.MethodPost, "/api/v1/todos", body)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TEST GET /todos

func TestGetAll_Returns200WithList(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	todos := []*domain.Todo{
		makeTodo("Task A", time.Now()),
		makeTodo("Task B", time.Now()),
	}
	repo.On("GetAll", mock.Anything).Return(todos, nil)

	w := dataRequest(router, http.MethodGet, "/api/v1/todos", "")

	assert.Equal(t, http.StatusOK, w.Code)
	var resp []handler.TodoResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp, 2)
}

// TEST GET /todos/:id

func TestGetByID_Found_Returns200(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	todo := makeTodo("Task A", time.Now())
	repo.On("GetByID", mock.Anything, todo.ID).Return(todo, nil)
	repo.On("GetDependents", mock.Anything, todo.ID).Return([]*domain.Todo{}, nil)

	w := dataRequest(router, http.MethodGet, "/api/v1/todos/"+todo.ID.String(), "")

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetByID_NotFound_Returns404(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	id := uuid.New()
	repo.On("GetByID", mock.Anything, id).Return(nil, domain.ErrNotFound)

	w := dataRequest(router, http.MethodGet, "/api/v1/todos/"+id.String(), "")

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetByID_InvalidID_Returns400(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	w := dataRequest(router, http.MethodGet, "/api/v1/todos/not-a-uuid", "")

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TEST PUT /todos/:id

func TestUpdate_Success_Returns200(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	todo := makeTodo("Task A", time.Date(2025, 10, 20, 0, 0, 0, 0, time.UTC))
	repo.On("GetByID", mock.Anything, todo.ID).Return(todo, nil)
	repo.On("Update", mock.Anything, todo).Return(nil)

	body := `{"title":"Updated Task A"}`
	w := dataRequest(router, http.MethodPut, "/api/v1/todos/"+todo.ID.String(), body)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUpdate_CircularDep_Returns422(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	taskA := makeTodo("Task A", time.Now())
	taskB := makeTodo("Task B", time.Now())
	taskB.DependsOnID = &taskA.ID

	repo.On("GetByID", mock.Anything, taskA.ID).Return(taskA, nil)
	repo.On("ExistsByID", mock.Anything, taskB.ID).Return(true, nil)
	repo.On("GetByID", mock.Anything, taskB.ID).Return(taskB, nil)

	body := fmt.Sprintf(`{"depends_on_id":"%s"}`, taskB.ID)
	w := dataRequest(router, http.MethodPut, "/api/v1/todos/"+taskA.ID.String(), body)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

// TEST DELETE /todos/:id

func TestDelete_NoDepents_Returns204(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	todo := makeTodo("Task A", time.Now())
	repo.On("GetByID", mock.Anything, todo.ID).Return(todo, nil)
	repo.On("GetDependents", mock.Anything, todo.ID).Return([]*domain.Todo{}, nil)
	repo.On("Delete", mock.Anything, todo.ID).Return(nil)

	w := dataRequest(router, http.MethodDelete, "/api/v1/todos/"+todo.ID.String(), "")

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestDelete_HasDependents_Returns409(t *testing.T) {
	repo := new(svcmocks.MockTodoRepository)
	svc := service.NewInstanceTodoService(repo)
	router := setupRouter(svc)

	taskA := makeTodo("Task A", time.Now())
	taskB := makeTodo("Task B", time.Now())
	repo.On("GetByID", mock.Anything, taskA.ID).Return(taskA, nil)
	repo.On("GetDependents", mock.Anything, taskA.ID).Return([]*domain.Todo{taskB}, nil)

	w := dataRequest(router, http.MethodDelete, "/api/v1/todos/"+taskA.ID.String(), "")

	assert.Equal(t, http.StatusConflict, w.Code)
}

// Helpers
// set data http requests
func dataRequest(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	var buf *bytes.Buffer
	if body != "" {
		buf = bytes.NewBufferString(body)
	} else {
		buf = bytes.NewBuffer(nil)
	}
	req, _ := http.NewRequest(method, path, buf)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}
