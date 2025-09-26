package loggo

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"
)

type ColorHandler struct {
	level slog.Level
	out   *os.File
}

func NewColorHandler(level slog.Level, out *os.File) *ColorHandler {
	return &ColorHandler{
		level: level,
		out:   out,
	}
}

var levelColors = map[slog.Level]string{
	slog.LevelDebug: "\033[36m", // Cyan
	slog.LevelWarn:  "\033[33m", // Yellow
	slog.LevelError: "\033[31m", // Red
}

func (h *ColorHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *ColorHandler) Handle(_ context.Context, r slog.Record) error {
	var buf bytes.Buffer
	color := levelColors[r.Level]
	reset := "\033[0m"
	timestamp := r.Time.Format(time.RFC3339)
	buf.WriteString(color)
	buf.WriteString("[")
	buf.WriteString(timestamp)
	buf.WriteString("] [")
	buf.WriteString(r.Level.String())
	buf.WriteString("] ")
	buf.WriteString(r.Message)
	r.Attrs(func(a slog.Attr) bool {
		buf.WriteString(" | ")
		buf.WriteString(a.Key)
		buf.WriteString("=")
		buf.WriteString(fmt.Sprint(a.Value))
		return true
	})
	buf.WriteString(reset)
	buf.WriteByte('\n')
	_, err := h.out.Write(buf.Bytes())
	return err
}

func (h *ColorHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}
func (h *ColorHandler) WithGroup(name string) slog.Handler {
	return h
}
