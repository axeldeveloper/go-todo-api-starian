package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/axeldeveloper/go-api-todo-starian/internal/dto"
	"github.com/axeldeveloper/go-api-todo-starian/internal/domain"
	"github.com/axeldeveloper/go-api-todo-starian/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TodoHandler handles HTTP requests for the Todo resource.
type TodoHandler struct {
	svc *service.TodoService
}

// NewTodoHandler creates a new TodoHandler.
func NewTodoHandler(svc *service.TodoService) *TodoHandler {
	return &TodoHandler{svc: svc}
}

// RegisterRoutes registers all Todo-related routes on the given router group.
func (h *TodoHandler) RegisterRoutes(rg *gin.RouterGroup) {
	todos := rg.Group("/todos")
	{
		todos.POST("", h.Create)
		todos.GET("", h.GetAll)
		todos.GET("/:id", h.GetByID)
		todos.PUT("/:id", h.Update)
		todos.DELETE("/:id", h.Delete)
	}
}

// ─── Request / Response DTOs ─────────────────────────────────────────────────

// CreateTodoRequest is the request body for creating a todo.
type CreateTodoRequest struct {
	Title       string  `json:"title"       binding:"required,max=255"`
	Description string  `json:"description"`
	Date        string  `json:"date"        binding:"required"` // RFC3339
	DependsOnID *string `json:"depends_on_id"`
}

// UpdateTodoRequest is the request body for updating a todo.
type UpdateTodoRequest struct {
	Title       *string `json:"title"        binding:"omitempty,max=255"`
	Description *string `json:"description"`
	Date        *string `json:"date"`
	Done        *bool   `json:"done"`
	DependsOnID *string `json:"depends_on_id"` // null JSON value clears dependency
	ClearDep    bool    `json:"clear_dependency"`
}

// TodoResponse is the API representation of a Todo item.
type TodoResponse struct {
	ID          string        `json:"id"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Date        string        `json:"date"`
	Done        bool          `json:"done"`
	DependsOnID *string       `json:"depends_on_id,omitempty"`
	DependsOn   *TodoResponse `json:"depends_on,omitempty"`
	CreatedAt   string        `json:"created_at"`
	UpdatedAt   string        `json:"updated_at"`
}

// ErrorResponse is the standard error payload.
type ErrorResponse struct {
	Error string `json:"error"`
}

// ─── Handlers ────────────────────────────────────────────────────────────────

// Create godoc
// @Summary     Create a new todo item
// @Description  Cria uma nova tarefa. Opcionalmente pode depender de outra tarefa existente.
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        body  body      CreateTodoRequest  true  "Dados da tarefa"
// @Success      201   {object}  TodoResponse
// @Failure      400   {object}  ErrorResponse  "Dados inválidos"
// @Failure      404   {object}  ErrorResponse  "Dependência não encontrada"
// @Failure      500   {object}  ErrorResponse
// @Router      /todos [post]
func (h *TodoHandler) Create(c *gin.Context) {
	var req CreateTodoRequest
	if !bindJSON(c, &req) {
		return
	}

	date, err := time.Parse(time.RFC3339, req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "date must be RFC3339 format"})
		return
	}

	input := dto.CreateTodoInput{
		Title:       req.Title,
		Description: req.Description,
		Date:        date,
	}

	if req.DependsOnID != nil {
		id, err := parseUUID(c, *req.DependsOnID)
		if err != nil {
			return
		}
		input.DependsOnID = &id
	}

	todo, err := h.svc.Create(c.Request.Context(), input)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toResponse(todo))
}

// GetAll godoc
// @Summary  List all todo items
// @Description  Retorna todas as tarefas com informações da dependência de cada uma.
// @Tags         todos
// @Produce      json
// @Success      200  {array}   TodoResponse
// @Failure      500  {object}  ErrorResponse
// @Router   /todos [get]
func (h *TodoHandler) GetAll(c *gin.Context) {
	todos, err := h.svc.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	resp := make([]TodoResponse, 0, len(todos))
	for _, t := range todos {
		resp = append(resp, toResponse(t))
	}
	c.JSON(http.StatusOK, resp)
}

// GetByID godoc
// @Summary  Get a todo item by ID
// @Description  Retorna uma tarefa pelo ID, incluindo sua dependência.
// @Tags         todos
// @Produce      json
// @Param        id   path      string  true  "UUID da tarefa"
// @Success      200  {object}  TodoResponse
// @Failure      400  {object}  ErrorResponse  "UUID inválido"
// @Failure      404  {object}  ErrorResponse  "Não encontrada"
// @Failure      500  {object}  ErrorResponse
// @Router   /todos/{id} [get]
func (h *TodoHandler) GetByID(c *gin.Context) {
	id, err := parseUUID(c, c.Param("id"))
	if err != nil {
		return
	}

	todo, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, toResponse(todo))
}

// Update godoc
// @Summary  Update a todo item
// @Description  Atualiza qualquer campo da tarefa. Ao alterar a data, todas as tarefas dependentes têm suas datas reajustadas recursivamente pelo mesmo delta.
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        id    path      string             true  "UUID da tarefa"
// @Param        body  body      UpdateTodoRequest  true  "Campos a atualizar"
// @Success      200   {object}  TodoResponse
// @Failure      400   {object}  ErrorResponse  "Dados inválidos"
// @Failure      404   {object}  ErrorResponse  "Não encontrada"
// @Failure      422   {object}  ErrorResponse  "Dependência circular"
// @Failure      500   {object}  ErrorResponse
// @Router   /todos/{id} [put]
func (h *TodoHandler) Update(c *gin.Context) {
	id, err := parseUUID(c, c.Param("id"))
	if err != nil {
		return
	}

	var req UpdateTodoRequest
	if !bindJSON(c, &req) {
		return
	}

	input := dto.UpdateTodoInput{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		Done:        req.Done,
		ClearDep:    req.ClearDep,
	}

	if req.Date != nil {
		parsed, err := time.Parse(time.RFC3339, *req.Date)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "date must be RFC3339 format"})
			return
		}
		input.Date = &parsed
	}

	if req.DependsOnID != nil {
		depID, err := parseUUID(c, *req.DependsOnID)
		if err != nil {
			return
		}
		input.DependsOnID = &depID
	}

	todo, err := h.svc.Update(c.Request.Context(), input)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, toResponse(todo))
}

// Delete godoc
// @Summary  Delete a todo item
// @Description  Remove uma tarefa. A exclusão é bloqueada se existirem outras tarefas dependendo desta.
// @Tags     todos
// @Produce  json
// @Param    id   path  string  true  "UUID da tarefa"
// @Success  204
// @Failure  400  {object}  ErrorResponse  "UUID inválido"
// @Failure  404  {object}  ErrorResponse  "Não encontrada"
// @Failure  409  {object}  ErrorResponse  "Possui dependentes"
// @Failure  500  {object}  ErrorResponse
// @Router   /todos/{id} [delete]
func (h *TodoHandler) Delete(c *gin.Context) {
	id, err := parseUUID(c, c.Param("id"))
	if err != nil {
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		handleServiceError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func bindJSON(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return false
	}
	return true
}

func parseUUID(c *gin.Context, raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid UUID format"})
		return uuid.Nil, err
	}
	return id, nil
}

func handleServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "todo not found"})
	case errors.Is(err, domain.ErrCircularDependency):
		c.JSON(http.StatusUnprocessableEntity, ErrorResponse{Error: "circular dependency detected"})
	case errors.Is(err, domain.ErrCannotDeleteWithDependents):
		c.JSON(http.StatusConflict, ErrorResponse{Error: "cannot delete: other todos depend on this item"})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
	}
}

func toResponse(t *domain.Todo) TodoResponse {
	resp := TodoResponse{
		ID:          t.ID.String(),
		Title:       t.Title,
		Description: t.Description,
		Date:        t.Date.Format(time.RFC3339),
		Done:        t.Done,
		CreatedAt:   t.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   t.UpdatedAt.Format(time.RFC3339),
	}

	if t.DependsOnID != nil {
		s := t.DependsOnID.String()
		resp.DependsOnID = &s
	}

	if t.DependsOn != nil {
		dep := toResponse(t.DependsOn)
		resp.DependsOn = &dep
	}

	return resp
}
