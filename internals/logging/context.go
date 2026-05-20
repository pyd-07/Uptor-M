package logging

import (
	"context"
	"log/slog"
)

type contextKey string

const (
	contextLoggerKey  contextKey = "logger"
	contextRequestID  contextKey = "request_id"
	contextUserID     contextKey = "user_id"
	contextOrgID      contextKey = "org_id"
	contextMonitorID  contextKey = "monitor_id"
	contextWorkerName contextKey = "worker"
)

func ContextWithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	if logger == nil {
		return ctx
	}
	return context.WithValue(ctx, contextLoggerKey, logger)
}

func FromContext(ctx context.Context) *slog.Logger {
	if ctx == nil {
		return slog.Default()
	}

	logger, ok := ctx.Value(contextLoggerKey).(*slog.Logger)
	if !ok || logger == nil {
		return slog.Default()
	}
	return logger
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return withStringField(ctx, contextRequestID, "request_id", requestID)
}

func WithUserID(ctx context.Context, userID string) context.Context {
	return withStringField(ctx, contextUserID, "user_id", userID)
}

func WithOrganizationID(ctx context.Context, organizationID string) context.Context {
	return withStringField(ctx, contextOrgID, "org_id", organizationID)
}

func WithMonitorID(ctx context.Context, monitorID string) context.Context {
	return withStringField(ctx, contextMonitorID, "monitor_id", monitorID)
}

func WithWorkerName(ctx context.Context, worker string) context.Context {
	return withStringField(ctx, contextWorkerName, "worker", worker)
}

func RequestID(ctx context.Context) string {
	return stringField(ctx, contextRequestID)
}

func UserID(ctx context.Context) string {
	return stringField(ctx, contextUserID)
}

func OrganizationID(ctx context.Context) string {
	return stringField(ctx, contextOrgID)
}

func MonitorID(ctx context.Context) string {
	return stringField(ctx, contextMonitorID)
}

func WorkerName(ctx context.Context) string {
	return stringField(ctx, contextWorkerName)
}

func withStringField(ctx context.Context, key contextKey, fieldName, value string) context.Context {
	if value == "" {
		return ctx
	}

	ctx = context.WithValue(ctx, key, value)
	logger := FromContext(ctx).With(slog.String(fieldName, value))
	return ContextWithLogger(ctx, logger)
}

func stringField(ctx context.Context, key contextKey) string {
	if ctx == nil {
		return ""
	}

	value, ok := ctx.Value(key).(string)
	if !ok {
		return ""
	}
	return value
}
