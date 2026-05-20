package logging

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	EnvironmentDevelopment = "development"
	EnvironmentProduction  = "production"
)

type Config struct {
	Environment string
	Level       slog.Level
	Output      io.Writer
	AddSource   bool
}

// New creates a production-safe logger with a graceful default configuration.
// When cfg is nil, the logger falls back to environment values and finally to
// development defaults so local runs keep readable output.
func New(cfg *Config) *slog.Logger {
	resolved := resolveConfig(cfg)

	handlerOptions := &slog.HandlerOptions{
		Level:     resolved.Level,
		AddSource: resolved.AddSource,
	}

	if resolved.Environment == EnvironmentProduction {
		return slog.New(slog.NewJSONHandler(resolved.Output, handlerOptions))
	}

	// Use custom handler for readable colored logs in development.
	return slog.New(&coloredHandler{
		output: resolved.Output,
		level:  resolved.Level,
	})
}

// coloredHandler outputs colored logs for development.
// It formats: timestamp [COLORED_LEVEL] message key=value ...
type coloredHandler struct {
	output io.Writer
	level  slog.Level
	mu     sync.Mutex
}

func (h *coloredHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *coloredHandler) Handle(ctx context.Context, record slog.Record) error {
	if !h.Enabled(ctx, record.Level) {
		return nil
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	timestamp := record.Time.Format("15:04:05.000")
	levelStr := colorizeLevel(record.Level)
	msg := record.Message

	// Write: timestamp [COLORED_LEVEL] message
	fmt.Fprintf(h.output, "%s %s %s", timestamp, levelStr, msg)

	// Append key=value attributes
	record.Attrs(func(attr slog.Attr) bool {
		fmt.Fprintf(h.output, " %s=%s", attr.Key, formatValue(attr.Value))
		return true
	})

	fmt.Fprint(h.output, "\n")
	return nil
}

func (h *coloredHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *coloredHandler) WithGroup(name string) slog.Handler {
	return h
}

func resolveConfig(cfg *Config) Config {
	if cfg == nil {
		cfg = &Config{}
	}

	environment := normalizeEnvironment(cfg.Environment)
	if environment == "" {
		environment = normalizeEnvironment(os.Getenv("APP_ENV"))
	}
	if environment == "" {
		environment = normalizeEnvironment(os.Getenv("GIN_MODE"))
	}
	if environment == "" {
		environment = EnvironmentDevelopment
	}

	level := cfg.Level
	if level == 0 {
		if parsed, ok := parseLevel(os.Getenv("LOG_LEVEL")); ok {
			level = parsed
		} else {
			level = slog.LevelInfo
		}
	}

	output := cfg.Output
	if output == nil {
		output = os.Stdout
	}

	return Config{
		Environment: environment,
		Level:       level,
		Output:      output,
		AddSource:   cfg.AddSource,
	}
}

func normalizeEnvironment(raw string) string {
	env := strings.ToLower(strings.TrimSpace(raw))
	switch env {
	case "", "dev", EnvironmentDevelopment:
		if env == "" {
			return ""
		}
		return EnvironmentDevelopment
	case "prod", EnvironmentProduction, "release":
		return EnvironmentProduction
	default:
		return EnvironmentDevelopment
	}
}

func parseLevel(raw string) (slog.Level, bool) {
	if strings.TrimSpace(raw) == "" {
		return 0, false
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(strings.TrimSpace(raw))); err != nil {
		return 0, false
	}
	return level, true
}

func colorizeLevel(level slog.Level) string {
	name := strings.ToUpper(level.String())
	switch {
	case level >= slog.LevelError:
		// Red for ERROR
		return "\x1b[31m" + name + "\x1b[0m"
	case level >= slog.LevelWarn:
		// Yellow for WARN
		return "\x1b[33m" + name + "\x1b[0m"
	case level >= slog.LevelInfo:
		// Cyan for INFO
		return "\x1b[36m" + name + "\x1b[0m"
	default:
		// Magenta for DEBUG
		return "\x1b[35m" + name + "\x1b[0m"
	}
}

func formatValue(value slog.Value) string {
	switch value.Kind() {
	case slog.KindString:
		return value.String()
	case slog.KindInt64:
		return fmt.Sprintf("%d", value.Int64())
	case slog.KindUint64:
		return fmt.Sprintf("%d", value.Uint64())
	case slog.KindFloat64:
		return fmt.Sprintf("%v", value.Float64())
	case slog.KindBool:
		return fmt.Sprintf("%v", value.Bool())
	case slog.KindDuration:
		return value.Duration().String()
	case slog.KindTime:
		return value.Time().Format(time.RFC3339Nano)
	default:
		return fmt.Sprintf("%v", value.Any())
	}
}

// GenerateRequestID creates a unique request ID for tracing.
// Falls back to timestamp-based ID if crypto/rand fails.
func GenerateRequestID() string {
	bytes := make([]byte, 12)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("req-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}

// LogHTTPRequest logs an HTTP request with consistent formatting and status-based levels.
// This helper reduces boilerplate in middleware.
func LogHTTPRequest(logger *slog.Logger, method, path string, status int, latency time.Duration, errMsg string) {
	if logger == nil {
		logger = slog.Default()
	}

	fields := []any{
		"method", method,
		"path", path,
		"status", status,
		"latency", latency.String(),
	}

	if errMsg != "" {
		fields = append(fields, "error", errMsg)
	}

	switch {
	case status >= http.StatusInternalServerError:
		logger.Error("request completed", fields...)
	case status >= http.StatusBadRequest:
		logger.Warn("request completed", fields...)
	default:
		logger.Info("request completed", fields...)
	}
}
