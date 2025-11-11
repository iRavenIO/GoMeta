package core

import (
	"log/slog"

	internalconfig "github.com/iRavenIO/GoMeta/internal/config"
	internalcontext "github.com/iRavenIO/GoMeta/internal/context"
	"github.com/iRavenIO/GoMeta/internal/logger"
	"github.com/iRavenIO/GoMeta/internal/output"
)

// Config is a type alias for backward compatibility.
type Config = internalconfig.Config

// DefaultConfig returns the default configuration.
// This is a compatibility helper that wraps internal/config.
func DefaultConfig() *Config {
	return internalconfig.DefaultConfig()
}

// NewLogger creates a new logger from logging configuration.
// This is a compatibility helper that wraps internal/logger.
func NewLogger(config internalconfig.LoggingConfig) *slog.Logger {
	output := "stdout"
	if config.Output != nil {
		output = *config.Output
	}

	loggerConfig := logger.Config{
		Level:  config.Level,
		Format: config.Format,
		Output: output,
	}

	adapter := logger.New(loggerConfig)

	// Extract the underlying *slog.Logger
	if slogAdapter, ok := adapter.(*logger.SlogAdapter); ok {
		return slogAdapter.Slog()
	}

	// Fallback: create a default logger
	return slog.Default()
}

// NewContext creates a new context with the provided config and logger.
// This is a compatibility helper that wraps internal/context.
func NewContext(config *internalconfig.Config, log *slog.Logger) *Context {
	return internalcontext.NewContext(config, log)
}

// NewCLIOutput creates a new CLI output formatter.
// This is a compatibility helper that wraps internal/output.
func NewCLIOutput(logger *slog.Logger) *output.CLIOutput {
	return output.NewCLIOutput(logger)
}
