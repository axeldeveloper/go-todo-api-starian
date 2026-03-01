package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	openapiui "github.com/PeterTakahashi/gin-openapi/openapiui"
	"github.com/axeldeveloper/go-api-todo-starian/internal/handler"
	"github.com/axeldeveloper/go-api-todo-starian/internal/middleware"
	"github.com/axeldeveloper/go-api-todo-starian/internal/repository"
	"github.com/axeldeveloper/go-api-todo-starian/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// @title TODO List API - Teste
// @version 1.0
// @description API REST para gerenciamento de tarefas com suporte a dependências e cascade de datas.
// @termsOfService http://swagger.io/terms/

// @contact.name   TODO API - Axel Alexander
// @contact.url    http://www.swagger.io/support
// @contact.email  axel_nomore@hotmail.com
// @host           localhost:8003
// @license.name   Apache 2.0
// @license.url    http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath /api/v1
func main() {
	cfg := loadConfig()
	log := middleware.Logger()

	pool, err := connectDB(cfg.DatabaseURL)
	if err != nil {
		log.Error("connect to database failed", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()
	log.Info("database connected")

	todoRepo := repository.NewInstanceTodoRepository(pool)
	todoSvc := service.NewInstanceTodoService(todoRepo)
	todoHandler := handler.NewTodoHandler(todoSvc)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.RequestLogger())
	r.Use(middleware.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Serve API docs at /docs
	r.GET("/docs/*any", openapiui.WrapHandler(openapiui.Config{
		SpecURL:      "/docs/openapi.json",
		SpecFilePath: "./docs/swagger.json",
		Title:        "TODO List API - Teste",
		Theme:        "dark", // or " light"
	}))

	api := r.Group("/api/v1")
	todoHandler.RegisterRoutes(api)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("server started",
			slog.String("addr", srv.Addr),
			slog.String("docs", fmt.Sprintf("http://localhost%s/docs", srv.Addr)),
		)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("forced shutdown", slog.Any("error", err))
		os.Exit(1)
	}
	log.Info("server stopped")
}

type config struct {
	Port        string
	DatabaseURL string
}

func loadConfig() config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8003"
	}

	dbURL := os.Getenv("DATABASE_URL")

	if dbURL == "" {
		dbURL = "postgres://postgres:pg7663@localhost:5432/todo_api_db?sslmode=disable"
	}

	return config{Port: port, DatabaseURL: dbURL}
}

func connectDB(url string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}

	return pool, nil
}
