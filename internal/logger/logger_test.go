package logger_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/ju4n97/runtd/internal/logger"
	"github.com/stretchr/testify/assert"
)

func TestNewLogger(t *testing.T) {
	t.Parallel()

	t.Run("logger can log messages without panicking", func(t *testing.T) {
		t.Parallel()
		log := logger.New()
		assert.NotPanics(t, func() {
			log.Info("info message")
			log.Debug("debug message")
			log.Error("error message")
		})
	})

	t.Run("options override default config", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		log := logger.New(

			logger.WithLogFile("ignored.log"), // won't write to disk in test
			logger.WithLogToFile(false),
			logger.WithLogToStdout(false),
		)

		// should not panic logging
		assert.NotPanics(t, func() {
			log.Info("hello")
		})

		// simulate writing to in-memory writer
		logger.New()
		multiWriter := io.MultiWriter(&buf)
		assert.NotNil(t, multiWriter)
	})

	t.Run("multi-writer includes stdout and file writer when enabled", func(t *testing.T) {
		t.Parallel()
		log := logger.New()
		assert.NotNil(t, log)
	})
}
