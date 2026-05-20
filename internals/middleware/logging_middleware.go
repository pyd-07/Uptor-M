package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/dto"
	"github.com/pyd-07/Uptor/internals/logging"
)

const (
	requestIDHeader = "X-Request-ID"
)

// RequestLoggingMiddleware keeps HTTP logs in one place and pushes request
// context into slog, so downstream layers can enrich logs without Gin coupling.
func RequestLoggingMiddleware(baseLogger *slog.Logger) gin.HandlerFunc {
	if baseLogger == nil {
		baseLogger = slog.Default()
	}

	return func(ctx *gin.Context) {
		startedAt := time.Now()
		requestID := strings.TrimSpace(ctx.GetHeader(requestIDHeader))
		if requestID == "" {
			requestID = newRequestID()
		}

		ctx.Header(requestIDHeader, requestID)
		ctx.Set(contextRequestID, requestID)

		path := ctx.FullPath()
		if path == "" {
			path = ctx.Request.URL.Path
		}

		requestCtx := ctx.Request.Context()
		requestCtx = logging.ContextWithLogger(requestCtx, baseLogger)
		requestCtx = logging.WithRequestID(requestCtx, requestID)
		ctx.Request = ctx.Request.WithContext(requestCtx)

		ctx.Next()

		latency := time.Since(startedAt)
		status := ctx.Writer.Status()
		requestLogger := logging.FromContext(ctx.Request.Context())
		fields := []any{
			"method", ctx.Request.Method,
			"path", path,
			"status", status,
			"latency", latency.String(),
		}

		if len(ctx.Errors) > 0 {
			fields = append(fields, "error", ctx.Errors.String())
		}

		switch {
		case status >= http.StatusInternalServerError:
			requestLogger.Error("request completed", fields...)
		case status >= http.StatusBadRequest:
			requestLogger.Warn("request completed", fields...)
		default:
			requestLogger.Info("request completed", fields...)
		}
	}
}

func PanicRecoveryMiddleware(baseLogger *slog.Logger) gin.HandlerFunc {
	if baseLogger == nil {
		baseLogger = slog.Default()
	}

	return func(ctx *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				requestLogger := logging.FromContext(ctx.Request.Context())
				if requestLogger == nil {
					requestLogger = baseLogger
				}

				requestLogger.Error(
					"panic recovered",
					"method", ctx.Request.Method,
					"path", ctx.Request.URL.Path,
					"error", fmt.Sprint(recovered),
					"stack", string(debug.Stack()),
				)

				ctx.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal server error"})
			}
		}()

		ctx.Next()
	}
}

func newRequestID() string {
	bytes := make([]byte, 12)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("req-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}
