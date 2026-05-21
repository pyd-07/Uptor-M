package workers

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/services"
)

const (
	emailWorkerPollInterval      = 15 * time.Second
	emailWorkerBatchSize         = 10
	emailWorkerMaxConcurrentJobs = 5
)

type EmailWorker struct {
	emails *services.EmailService
	logger *slog.Logger

	pollInterval      time.Duration
	batchSize         int
	maxConcurrentJobs int

	mu       sync.Mutex
	inFlight map[string]bool
}

func NewEmailWorker(emails *services.EmailService, logger *slog.Logger) *EmailWorker {
	if logger == nil {
		logger = slog.Default()
	}

	return &EmailWorker{
		emails:            emails,
		logger:            logger,
		pollInterval:      emailWorkerPollInterval,
		batchSize:         emailWorkerBatchSize,
		maxConcurrentJobs: emailWorkerMaxConcurrentJobs,
		inFlight:          make(map[string]bool),
	}
}

func (w *EmailWorker) Start(ctx context.Context) {
	w.logger.Info("email worker started", "poll_interval", w.pollInterval.String(), "batch_size", w.batchSize, "max_concurrent_jobs", w.maxConcurrentJobs)
	defer w.logger.Info("email worker stopped")

	w.runPoll(ctx)

	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.runPoll(ctx)
		}
	}
}

func (w *EmailWorker) runPoll(ctx context.Context) {
	alerts, err := w.emails.ListPending(ctx, w.batchSize)
	if err != nil {
		w.logger.Error("failed to load pending email alerts", "error", err)
		return
	}
	if len(alerts) == 0 {
		return
	}

	sem := make(chan struct{}, w.maxConcurrentJobs)
	var wg sync.WaitGroup

schedule:
	for _, alert := range alerts {
		if !w.startEmail(alert.ID) {
			continue
		}

		select {
		case <-ctx.Done():
			w.finishEmail(alert.ID)
			break schedule
		case sem <- struct{}{}:
		}

		wg.Add(1)
		go func(alert models.EmailAlertDelivery) {
			defer wg.Done()
			defer func() { <-sem }()
			defer w.finishEmail(alert.ID)

			if err := w.emails.ProcessEmailAlert(ctx, alert); err != nil {
				w.logger.Debug("email alert processing completed with error", "email_alert_id", alert.ID, "error", err)
			}
		}(alert)
	}

	wg.Wait()
}

func (w *EmailWorker) startEmail(emailAlertID string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.inFlight[emailAlertID] {
		return false
	}
	w.inFlight[emailAlertID] = true
	return true
}

func (w *EmailWorker) finishEmail(emailAlertID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.inFlight, emailAlertID)
}
