package loggo_test

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	cLogr "github.com/sambath-selvaraj/loggo"
	"github.com/stretchr/testify/assert"
)

func TestLogFileCreation(t *testing.T) {
	dir := "./testlogs1"
	defer os.RemoveAll(dir)

	cLogr.New(dir, 1024*10, 5, cLogr.LevelInfo, true)
	cLogr.Info("test log")

	files, _ := os.ReadDir(dir)
	assert.GreaterOrEqual(t, len(files), 1, "log file should be created")
}

func TestLogRotation(t *testing.T) {
	dir := "./testlogs2"
	defer os.RemoveAll(dir)

	cLogr.New(dir, 1, 5, cLogr.LevelInfo, true) // Very small max size to trigger rotation

	for i := 0; i < 50; i++ {
		cLogr.Info(strings.Repeat("x", 50))
	}

	files, _ := os.ReadDir(dir)
	var rotatedCount int
	for _, f := range files {
		if strings.HasPrefix(f.Name(), "logfile_") {
			rotatedCount++
		}
	}
	assert.Greater(t, rotatedCount, 0, "rotation should create timestamped files")
}

func TestLogRetention(t *testing.T) {
	dir := "./testlogs3"
	defer os.RemoveAll(dir)

	cLogr.New(dir, 1, 3, cLogr.LevelDebug, true)

	for i := 0; i < 10; i++ {
		cLogr.Info(strings.Repeat("a", 100))
		time.Sleep(10 * time.Millisecond) // Ensure different timestamps
		cLogr.Error(strings.Repeat("b", 100))
		time.Sleep(10 * time.Millisecond)
		cLogr.Warn(strings.Repeat("c", 100))
		time.Sleep(10 * time.Millisecond)
		cLogr.Debug(strings.Repeat("d", 100))
	}

	files, _ := os.ReadDir(dir)
	var rotated []os.DirEntry
	for _, f := range files {
		if strings.HasPrefix(f.Name(), "logfile_") {
			rotated = append(rotated, f)
		}
	}

	assert.LessOrEqual(t, len(rotated), 3, "should retain only the configured max log files")
}

func TestLogJson(t *testing.T) {
	dir := "./testlogs4"
	defer os.RemoveAll(dir)

	cLogr.New(dir, 1024*10, 5, cLogr.LevelInfo, false)

	jsonStr := `{"user":"john","id":123}`
	cLogr.LogJson("testing json", jsonStr)

	content, err := os.ReadFile(filepath.Join(dir, "current_file.log"))
	assert.NoError(t, err)
	assert.Contains(t, string(content), `"user":"john"`)
}

func TestTeeHandler(t *testing.T) {
	dir := "./testlogs5"
	defer os.RemoveAll(dir)
	_ = os.MkdirAll(dir, 0755)

	file, err := os.CreateTemp(dir, "console_output")
	assert.NoError(t, err)
	defer file.Close()

	fileHandler := slog.NewJSONHandler(file, &slog.HandlerOptions{Level: slog.LevelInfo})
	consoleHandler := slog.NewTextHandler(file, &slog.HandlerOptions{Level: slog.LevelInfo})

	tee := cLogr.NewTeeHandler(fileHandler, consoleHandler)
	logger := slog.New(tee)
	logger.Info("tee log test", "k", "v")

	content, err := os.ReadFile(file.Name())
	assert.NoError(t, err)
	assert.Contains(t, string(content), "tee log test")
	assert.Contains(t, string(content), `"k":"v"`)
}

func TestLoggerClose(t *testing.T) {
	dir := "./testlogs6"
	defer os.RemoveAll(dir)

	logger := cLogr.New(dir, 1024*10, 5, cLogr.LevelInfo, false)
	logger.Info("test message")

	// Close should succeed
	err := logger.Close()
	assert.NoError(t, err)

	// Multiple closes should be safe
	err = logger.Close()
	assert.NoError(t, err)

	// Should still be able to log after close (will reopen file)
	logger.Info("message after close")
}
