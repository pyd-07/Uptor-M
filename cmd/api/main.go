package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/pyd-07/Uptor/internals/database"
	"github.com/pyd-07/Uptor/internals/logging"
	"github.com/pyd-07/Uptor/internals/repositories"
	"github.com/pyd-07/Uptor/internals/routes"
	"github.com/pyd-07/Uptor/internals/services"
	"github.com/pyd-07/Uptor/internals/workers"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file loaded; using process environment")
	}

	logger := logging.New(nil)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.NewPool(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	router := routes.SetupRoutes(db, logger)

	monitorRepository := repositories.NewMonitorRepository(db)
	monitorCheckRepository := repositories.NewMonitorCheckRepository(db)
	monitorService := services.NewMonitorService(db, monitorRepository, monitorCheckRepository)
	workerLogger := logging.FromContext(logging.WithWorkerName(context.Background(), "uptime-worker"))
	uptimeWorker := workers.NewUptimeWorker(monitorService, workerLogger)

	var workerWG sync.WaitGroup

	// The API and workers share one root context so SIGINT/SIGTERM cancels
	// in-flight uptime checks and email sends before the database pool is closed.
	workerWG.Add(1)
	go func() {
		defer workerWG.Done()
		uptimeWorker.Start(ctx)
	}()

	if emailSender, err := services.NewResendSender(
		os.Getenv("RESEND_API_KEY"),
		firstNonEmpty(os.Getenv("ALERT_EMAIL_FROM"), os.Getenv("RESEND_FROM_EMAIL")),
		os.Getenv("RESEND_BASE_URL"),
		&http.Client{Timeout: 10 * time.Second},
	); err != nil {
		logger.Warn("email worker disabled; resend configuration is incomplete", "error", err)
	} else {
		emailAlertRepository := repositories.NewEmailAlertRepository(db)
		emailLogger := logging.FromContext(logging.WithWorkerName(context.Background(), "email-worker"))
		emailService := services.NewEmailService(emailAlertRepository, emailSender, emailLogger)
		emailWorker := workers.NewEmailWorker(emailService, emailLogger)

		workerWG.Add(1)
		go func() {
			defer workerWG.Done()
			emailWorker.Start(ctx)
		}()
	}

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
	workerWG.Wait()
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
