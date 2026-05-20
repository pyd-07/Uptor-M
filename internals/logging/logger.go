package logging

import (
	"io"
	"log/slog"
	"os"
	"strings"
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
		handlerOptions.ReplaceAttr = productionReplaceAttr
		return slog.New(slog.NewJSONHandler(resolved.Output, handlerOptions))
	}

	handlerOptions.ReplaceAttr = developmentReplaceAttr
	return slog.New(slog.NewTextHandler(resolved.Output, handlerOptions))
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

func developmentReplaceAttr(_ []string, attr slog.Attr) slog.Attr {
	switch attr.Key {
	case slog.TimeKey:
		return slog.String("timestamp", attr.Value.Time().Format("15:04:05.000"))
	case slog.LevelKey:
		level := attr.Value.Any().(slog.Level)
		return slog.String("level", colorizeLevel(level))
	default:
		return attr
	}
}

func productionReplaceAttr(_ []string, attr slog.Attr) slog.Attr {
	switch attr.Key {
	case slog.TimeKey:
		return slog.Attr{Key: "timestamp", Value: attr.Value}
	default:
		return attr
	}
}

func colorizeLevel(level slog.Level) string {
	name := strings.ToUpper(level.String())
	switch {
	case level >= slog.LevelError:
		return "\x1b[31m" + name + "\x1b[0m"
	case level >= slog.LevelWarn:
		return "\x1b[33m" + name + "\x1b[0m"
	case level >= slog.LevelInfo:
		return "\x1b[36m" + name + "\x1b[0m"
	default:
		return "\x1b[35m" + name + "\x1b[0m"
	}
}
