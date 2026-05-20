package workers

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/services"
)

const (
	workerPollInterval      = 30 * time.Second
	workerMaxConcurrentJobs = 10

	monitorStatusUp   = "up"
	monitorStatusDown = "down"
)

type UptimeWorker struct {
	monitors *services.MonitorService
	client   *http.Client
	logger   *slog.Logger

	pollInterval      time.Duration
	maxConcurrentJobs int

	mu          sync.Mutex
	lastChecked map[string]time.Time
	inFlight    map[string]bool
}

func NewUptimeWorker(monitors *services.MonitorService, logger *slog.Logger) *UptimeWorker {
	if logger == nil {
		logger = slog.Default()
	}

	return &UptimeWorker{
		monitors:          monitors,
		client:            &http.Client{},
		logger:            logger,
		pollInterval:      workerPollInterval,
		maxConcurrentJobs: workerMaxConcurrentJobs,
		lastChecked:       make(map[string]time.Time),
		inFlight:          make(map[string]bool),
	}
}

func (w *UptimeWorker) Start(ctx context.Context) {
	w.logger.Info("uptime worker started", "poll_interval", w.pollInterval.String(), "max_concurrent_jobs", w.maxConcurrentJobs)
	defer w.logger.Info("uptime worker stopped")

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

func (w *UptimeWorker) runPoll(ctx context.Context) {
	monitors, err := w.monitors.ListActiveForChecking(ctx)
	if err != nil {
		w.logger.Error("failed to load active monitors", "error", err)
		return
	}

	jobs := w.dueMonitors(monitors, time.Now())
	if len(jobs) == 0 {
		return
	}

	// A small semaphore gives contributors simple goroutine-based concurrency
	// while still protecting the API process and database from unbounded work.
	sem := make(chan struct{}, w.maxConcurrentJobs)
	var wg sync.WaitGroup

schedule:
	for _, monitor := range jobs {
		select {
		case <-ctx.Done():
			break schedule
		case sem <- struct{}{}:
		}

		wg.Add(1)
		go func(monitor models.Monitor) {
			defer wg.Done()
			defer func() { <-sem }()
			defer w.finishMonitor(monitor.ID)

			w.checkMonitor(ctx, monitor)
		}(monitor)
	}

	wg.Wait()
}

func (w *UptimeWorker) dueMonitors(monitors []models.Monitor, now time.Time) []models.Monitor {
	w.mu.Lock()
	defer w.mu.Unlock()

	due := make([]models.Monitor, 0, len(monitors))
	for _, monitor := range monitors {
		if w.inFlight[monitor.ID] {
			continue
		}

		lastChecked, exists := w.lastChecked[monitor.ID]
		if exists && now.Sub(lastChecked) < time.Duration(monitor.IntervalSec)*time.Second {
			continue
		}

		// The worker owns scheduling state. The service still owns business
		// persistence, which keeps HTTP execution out of repositories.
		w.lastChecked[monitor.ID] = now
		w.inFlight[monitor.ID] = true
		due = append(due, monitor)
	}

	return due
}

func (w *UptimeWorker) finishMonitor(monitorID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.inFlight, monitorID)
}

func (w *UptimeWorker) checkMonitor(ctx context.Context, monitor models.Monitor) {
	timeout := time.Duration(monitor.TimeoutMs) * time.Millisecond
	checkCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	startedAt := time.Now()
	result := services.MonitorCheckResult{
		MonitorID:  monitor.ID,
		Status:     monitorStatusDown,
		CheckedAt:  startedAt.UTC(),
		StatusCode: 0,
	}

	request, err := http.NewRequestWithContext(checkCtx, http.MethodGet, monitor.URL, nil)
	if err != nil {
		message := fmt.Sprintf("build request: %v", err)
		result.ErrorMessage = &message
		w.persistResult(ctx, monitor, result, startedAt)
		return
	}

	response, err := w.client.Do(request)
	result.ResponseTimeMs = int(time.Since(startedAt).Milliseconds())
	if err != nil {
		message := err.Error()
		result.ErrorMessage = &message
		w.persistResult(ctx, monitor, result, startedAt)
		return
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, response.Body)

	result.StatusCode = response.StatusCode
	if response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusBadRequest {
		result.Status = monitorStatusUp
	} else {
		message := fmt.Sprintf("unexpected status code: %d", response.StatusCode)
		result.ErrorMessage = &message
	}

	w.persistResult(ctx, monitor, result, startedAt)
}

func (w *UptimeWorker) persistResult(ctx context.Context, monitor models.Monitor, result services.MonitorCheckResult, startedAt time.Time) {
	if result.ResponseTimeMs == 0 {
		result.ResponseTimeMs = int(time.Since(startedAt).Milliseconds())
	}

	if _, err := w.monitors.RecordCheckResult(ctx, result); err != nil {
		w.logger.Error(
			"failed to persist monitor check",
			"monitor_id", monitor.ID,
			"url", monitor.URL,
			"error", err,
		)
		return
	}

	w.logger.Info(
		"monitor checked",
		"monitor_id", monitor.ID,
		"url", monitor.URL,
		"status", result.Status,
		"status_code", result.StatusCode,
		"response_time_ms", result.ResponseTimeMs,
	)
}
