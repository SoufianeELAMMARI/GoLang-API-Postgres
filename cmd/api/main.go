package main

import (
	"context"
	"golanghello/config"
	"golanghello/internal/handlers"
	"golanghello/internal/middleware"
	"golanghello/internal/repository"
	"golanghello/internal/service"
	"golanghello/pkg/database"
	"golanghello/pkg/response"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.InitDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize layers
	taskRepo := repository.NewTaskRepository(db)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handlers.NewTaskHandler(taskService)

	// Setup routes
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "healthy"})
	})

	mux.HandleFunc("/tasks", middleware.Chain(
		taskHandler.HandleTasks,
		middleware.CORS,
		middleware.Logging,
	))

	mux.HandleFunc("/tasks/update", middleware.Chain(
		taskHandler.UpdateTask,
		middleware.CORS,
		middleware.Logging,
	))

	mux.HandleFunc("/tasks/delete", middleware.Chain(
		taskHandler.DeleteTask,
		middleware.CORS,
		middleware.Logging,
	))

	// Setup server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	// Start server
	go func() {
		log.Printf("🚀 Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
