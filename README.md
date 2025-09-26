# loggo

A high-performance, thread-safe, and extensible logging package for Go. Supports file rotation, colored console output, and multiple handlers (tee). Designed for efficiency and reliability, especially on Windows.

## Features
- Structured logging using Go's slog API
- File rotation based on size and max file count
- Buffered file writes for performance
- Colored console output
- Tee handler for multi-destination logging
- Thread-safe (mutex protected)
- Easy singleton usage and custom logger instantiation

## Installation

```
go get github.com/sambath-selvaraj/loggo
```

## Usage

```go
import "github.com/sambath-selvaraj/loggo"

func main() {
    // Initialize logger (singleton)
    loggo.New("./logs", 10*1024*1024, 5, loggo.LevelInfo, true)
    loggo.Info("App started", "version", "1.0.0")
    loggo.Warn("Low disk space")
    loggo.Error("Database error", "retry", true)
    loggo.Debug("Debugging", "step", 1)
    loggo.LogJson("Received payload", `{"user":"admin"}`)
    loggo.Close()
}
```

### Custom Logger Instance

```go
logger := loggo.New("./custom_logs", 1024*1024, 3, loggo.LevelDebug, false)
logger.Info("Custom logger initialized")
logger.Close()
```

## File Rotation
- Log files are rotated when they exceed the configured size.
- Old log files are renamed with a timestamp.
- Only the latest N log files are kept (configurable).

## Testing
Run all tests:
```
go test -v
```

## Example Output
```
[2025-09-11T09:53:19] [INFO] App started | version=1.0.0
[2025-09-11T09:53:20] [WARN] Low disk space
[2025-09-11T09:53:21] [ERROR] Database error | retry=true
```

## Contributing
Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.

## License
MIT
