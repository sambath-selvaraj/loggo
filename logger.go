package loggo

import (
	"bufio"
	"context"
	"encoding/json"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	logFilePrefix        = "logfile_"
	logFileExt           = ".log"
	logFileDateFmt       = "2006-01-02T15_04_05"
	currentLog           = "current_file.log"
	LevelDebug     Level = -4
	LevelInfo      Level = 0
	LevelWarn      Level = 4
	LevelError     Level = 8
)

type Level int

type Logger struct {
	dir        string
	maxSize    int64
	maxFiles   int
	filePath   string
	instance   *slog.Logger
	logMu      sync.Mutex
	rotateMu   sync.Mutex
	file       *os.File
	toConsole  bool
	bufWriter  *bufio.Writer // Buffered writer for file
	cachedSize int64         // Cache file size for efficiency
}

var (
	once     sync.Once
	instance *Logger
)

// Exported singleton accessor
func getInstance() *Logger {
	once.Do(initDefaultLogger)
	return instance
}

func initDefaultLogger() {
	if instance == nil {
		instance = New("./logs", 10*1024*1024, 5, LevelInfo, false)
	}
}

// New creates and initializes a new Logger instance.
func New(dir string, maxSizeBytes int64, maxFiles int, logLevel Level, toConsole bool) *Logger {
	logger := &Logger{
		filePath:  filepath.Join(dir, currentLog),
		dir:       dir,
		maxSize:   maxSizeBytes,
		maxFiles:  maxFiles,
		toConsole: toConsole,
	}
	_ = os.MkdirAll(dir, 0755)
	logger.rotateAndSetLogger(slog.Level(logLevel))
	logger.log(slog.LevelInfo, "Logger initialized")

	// Update global instance for singleton pattern
	instance = logger
	return logger
}

func (l *Logger) rotateAndSetLogger(logLevel slog.Level) {
	l.rotateMu.Lock()
	defer l.rotateMu.Unlock()

	filePath := l.getRotatedFileName()
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		// Fallback to stderr if file opening fails
		log.Printf("failed to open log file %s: %v, using stderr", filePath, err)
		if l.file != nil {
			return // Keep using existing file
		}
		file = os.Stderr
		filePath = "stderr"
	}

	// Close previous file if it exists and is not stderr (only if not already closed)
	if l.file != nil && l.file != os.Stderr {
		if err := l.file.Close(); err != nil {
			log.Printf("failed to close previous log file: %v", err)
		}
	}

	l.file = file
	l.filePath = filePath

	// Buffered writer setup
	if file != os.Stderr {
		l.bufWriter = bufio.NewWriterSize(file, 32*1024) // 32KB buffer
		// Update cachedSize
		fi, err := file.Stat()
		if err == nil {
			l.cachedSize = fi.Size()
		} else {
			l.cachedSize = 0
		}
	} else {
		l.bufWriter = nil
		l.cachedSize = 0
	}

	fileHandler := slog.NewJSONHandler(file, &slog.HandlerOptions{Level: logLevel})

	var handler slog.Handler = fileHandler
	if l.toConsole {
		consoleHandler := NewColorHandler(logLevel, os.Stdout)
		handler = NewTeeHandler(fileHandler, consoleHandler)
	}

	l.instance = slog.New(handler)
	l.cleanupOldLogs()
}

func (l *Logger) getRotatedFileName() string {
	if l.filePath == "" {
		return filepath.Join(l.dir, currentLog)
	}

	// Use cachedSize if available
	var size int64
	fi, err := os.Stat(l.filePath)
	if err != nil {
		// File doesn't exist or error - use current_logfile
		return filepath.Join(l.dir, currentLog)
	} else {
		size = fi.Size()
	}

	if size > l.maxSize {
		// Flush and close buffered writer before closing file
		if l.bufWriter != nil {
			if err := l.bufWriter.Flush(); err != nil {
				log.Printf("failed to flush buffer before rotation: %v", err)
			}
			l.bufWriter = nil
		}
		// Close current file before renaming
		if l.file != nil && l.file != os.Stderr {
			if err := l.file.Close(); err != nil {
				log.Printf("failed to close current file: %v", err)
			}
			l.file = nil // Mark as closed
		}
		// Rotate current_logfile to timestamped file
		timestamped := l.newLogFile()
		err = os.Rename(l.filePath, timestamped)
		if err != nil {
			log.Printf("failed to rename %s to %s: %v", l.filePath, timestamped, err)
		}
		return filepath.Join(l.dir, currentLog) // Start fresh current_logfile.log
	}

	// Still valid, reuse it
	return l.filePath
}

func (l *Logger) newLogFile() string {
	filename := logFilePrefix + time.Now().Format(logFileDateFmt) + logFileExt
	return filepath.Join(l.dir, filename)
}

func (l *Logger) cleanupOldLogs() {
	files, err := os.ReadDir(l.dir)
	if err != nil {
		return
	}

	// Filter only log files and collect their names
	logNames := make([]string, 0, len(files))
	for _, file := range files {
		if !file.IsDir() && strings.HasPrefix(file.Name(), logFilePrefix) && strings.HasSuffix(file.Name(), logFileExt) {
			logNames = append(logNames, file.Name())
		}
	}

	if len(logNames) <= l.maxFiles {
		return
	}

	sort.Strings(logNames)

	for _, name := range logNames[:len(logNames)-l.maxFiles] {
		_ = os.Remove(filepath.Join(l.dir, name))
	}
}

func (l *Logger) log(level slog.Level, msg string, attrs ...any) {
	// Check for rotation before locking
	needRotate := l.shouldRotate()
	if needRotate {
		log.Printf("[DEBUG] Rotating log file: size exceeded for %s", l.filePath)
		l.rotateAndSetLogger(level)
	}

	l.logMu.Lock()
	log.Printf("[DEBUG] Writing log entry: %s", msg)
	l.instance.Log(context.TODO(), level, msg, attrs...)
	if l.bufWriter != nil {
		if err := l.bufWriter.Flush(); err != nil {
			log.Printf("failed to flush log buffer: %v", err)
		}
		// Update cachedSize after flush
		if l.file != nil && l.file != os.Stderr {
			fi, err := l.file.Stat()
			if err == nil {
				l.cachedSize = fi.Size()
			}
		}
	}
	l.logMu.Unlock()
}

func (l *Logger) shouldRotate() bool {
	if l.filePath == "" {
		return true
	}
	// Use cachedSize if available
	if l.cachedSize > l.maxSize {
		return true
	}
	fi, err := os.Stat(l.filePath)
	if err != nil {
		return true
	}
	return fi.Size() > l.maxSize
}

func Info(msg string, attrs ...any)      { getInstance().log(slog.LevelInfo, msg, attrs...) }
func Warn(msg string, attrs ...any)      { getInstance().log(slog.LevelWarn, msg, attrs...) }
func Error(msg string, attrs ...any)     { getInstance().log(slog.LevelError, msg, attrs...) }
func Debug(msg string, attrs ...any)     { getInstance().log(slog.LevelDebug, msg, attrs...) }
func LogJson(msg string, jsonStr string) { getInstance().logJSON(msg, jsonStr) }
func Fatal(msg string, attrs ...any) {
	getInstance().log(slog.LevelError, msg, attrs...)
	os.Exit(1)
}

// Close properly closes the logger and releases resources
func Close() error {
	return getInstance().Close()
}

// Close properly closes the logger file and releases resources
func (l *Logger) Close() error {
	l.logMu.Lock()
	defer l.logMu.Unlock()

	if l.bufWriter != nil {
		if err := l.bufWriter.Flush(); err != nil {
			log.Printf("failed to flush log buffer on close: %v", err)
		}
	}
	if l.file != nil && l.file != os.Stderr {
		err := l.file.Close()
		l.file = nil
		return err
	}
	return nil
}

// Instance methods for direct use

func (l *Logger) Info(msg string, attrs ...any)  { l.log(slog.LevelInfo, msg, attrs...) }
func (l *Logger) Warn(msg string, attrs ...any)  { l.log(slog.LevelWarn, msg, attrs...) }
func (l *Logger) Error(msg string, attrs ...any) { l.log(slog.LevelError, msg, attrs...) }
func (l *Logger) Debug(msg string, attrs ...any) { l.log(slog.LevelDebug, msg, attrs...) }
func (l *Logger) logJSON(msg string, jsonStr string) {
	var jsonData map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &jsonData)
	if err != nil {
		l.log(slog.LevelError, "Failed to parse JSON", "error", err.Error())
		return
	}

	l.log(slog.LevelInfo, msg, "Object", jsonData)
}
