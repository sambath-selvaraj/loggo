package loggo_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	cLogr "github.com/sambath-selvaraj/loggo"
	"github.com/stretchr/testify/assert"
)

var dir = "./test_logs"

func init() {
	//_ = os.RemoveAll(dir)
	_ = os.MkdirAll(dir, 0755)
	cLogr.New(dir, 1024*1024, 5, cLogr.LevelInfo, true)
}

func getLatestLogFile(dir string) string {
	files, _ := os.ReadDir(dir)
	var latest string
	var latestMod time.Time
	for _, file := range files {
		info, _ := file.Info()
		if info.ModTime().After(latestMod) {
			latestMod = info.ModTime()
			latest = filepath.Join(dir, file.Name())
		}
	}
	return latest
}

func readLogFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestLogger_Info(t *testing.T) {
	cLogr.Info("Server started", "port", 8080)
	content := readLogFile(getLatestLogFile(dir))

	assert.Contains(t, content, "Server started")
	assert.Contains(t, content, `"port":8080`)
}

func TestLogger_Warn(t *testing.T) {
	cLogr.Warn("Disk warning")
	content := readLogFile(getLatestLogFile(dir))
	assert.Contains(t, content, "Disk warning")
}

func TestLogger_Error(t *testing.T) {
	cLogr.Error("Database failure", "retry", true)
	content := readLogFile(getLatestLogFile(dir))
	assert.Contains(t, content, "Database failure")
	assert.Contains(t, content, `"retry":true`)
}

func TestLogger_Debug(t *testing.T) {
	cLogr.New(dir, 1024*1024, 5, cLogr.LevelDebug, true)
	cLogr.Debug("Debugging request")
	content := readLogFile(getLatestLogFile(dir))
	assert.Contains(t, content, "Debugging request")
}

func TestLogger_LogJSON(t *testing.T) {
	cLogr.LogJson("Payload received", `{"user":"admin","status":"ok"}`)
	content := readLogFile(getLatestLogFile(dir))

	assert.Contains(t, content, `"user":"admin"`)
	assert.Contains(t, content, `"status":"ok"`)
}

func TestLogger_Rotation(t *testing.T) {
	for i := 0; i < 1000; i++ {
		cLogr.Info("Filling logs", "i", i)
		time.Sleep(10 * time.Millisecond)
	}

	files, _ := os.ReadDir(dir)
	count := 0
	for _, f := range files {
		if strings.HasPrefix(f.Name(), "logfile_") {
			count++
		}
	}
	assert.LessOrEqual(t, count, 5)
}

func TestFileRotationLogic(t *testing.T) {
	tempDir := "./test_rotation_logs"
	_ = os.RemoveAll(tempDir)
	_ = os.MkdirAll(tempDir, 0755)

	// Use a very small maxSize to force rotation quickly
	logger := cLogr.New(tempDir, 1024, 3, cLogr.LevelInfo, false)

	// Write enough logs to trigger rotation multiple times
	for i := 0; i < 200; i++ {
		logger.Info("Rotation test entry", "entry", i)
	}

	// Ensure all logs are flushed and files are closed
	_ = logger.Close()

	files, _ := os.ReadDir(tempDir)
	var rotatedFiles, currentFileExists int

	// Debug: print file names and sizes
	for _, f := range files {
		info, _ := f.Info()
		t.Logf("File: %s, Size: %d bytes", f.Name(), info.Size())
		if strings.HasPrefix(f.Name(), "logfile_") {
			rotatedFiles++
		}
		if f.Name() == "current_file.log" {
			currentFileExists++
		}
	}

	assert.GreaterOrEqual(t, rotatedFiles, 1, "Should have at least one rotated file")
	assert.Equal(t, 1, currentFileExists, "Should have one current_file.log")
	assert.LessOrEqual(t, rotatedFiles, 3, "Should not exceed maxFiles for rotation")

	// Optionally, check for rename errors in the logs
	for _, f := range files {
		if strings.HasPrefix(f.Name(), "logfile_") || f.Name() == "current_file.log" {
			content := readLogFile(filepath.Join(tempDir, f.Name()))
			assert.NotContains(t, content, "failed to rename", "No rename errors should be present")
		}
	}

	// Clean up after assertions
	_ = os.RemoveAll(tempDir)
}
