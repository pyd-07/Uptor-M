package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/pyd-07/Uptor/internals/database"
	"github.com/pyd-07/Uptor/internals/repositories"
	"github.com/pyd-07/Uptor/internals/routes"
	"github.com/pyd-07/Uptor/internals/services"
	"github.com/pyd-07/Uptor/internals/workers"

	"github.com/gin-gonic/gin"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file loaded; using process environment")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.NewPool(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	router := gin.Default()

	routes.SetupRoutes(router, db)

	monitorRepository := repositories.NewMonitorRepository(db)
	monitorCheckRepository := repositories.NewMonitorCheckRepository(db)
	monitorService := services.NewMonitorService(db, monitorRepository, monitorCheckRepository)
	uptimeWorker := workers.NewUptimeWorker(monitorService, logger)

	// The API and worker share one root context so SIGINT/SIGTERM cancels
	// in-flight HTTP checks before the database pool is closed.
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		uptimeWorker.Start(ctx)
	}()

	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("server shutdown failed", "error", err)
		}
	}()

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}

	stop()
	<-workerDone
}
