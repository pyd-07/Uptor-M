package middleware

import (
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
			requestID = logging.GenerateRequestID()
		}

		ctx.Header(requestIDHeader, requestID)
		ctx.Set("request_id", requestID)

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

		errMsg := ""
		if len(ctx.Errors) > 0 {
			errMsg = ctx.Errors.String()
		}

		logging.LogHTTPRequest(requestLogger, ctx.Request.Method, path, status, latency, errMsg)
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
