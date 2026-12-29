package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	logFile    = "/var/log/jfmo/jfmo.log"
	maxSizeMB  = 10
	maxAgeDays = 30
)

// handler writes each record as "time | LEVEL | message | key=value".
type handler struct {
	out    io.Writer
	level  slog.Level
	fields string
	prefix string
	mu     *sync.Mutex
}

// Init logs to the console and to the log file, each from its own level. A file that cannot be
// written is reported and left out.
func Init(console io.Writer, consoleLevel, fileLevel slog.Level) {
	handlers := []slog.Handler{&handler{out: console, level: consoleLevel, mu: &sync.Mutex{}}}

	err := os.MkdirAll(filepath.Dir(logFile), 0o755)
	if err == nil {
		var f *os.File
		if f, err = os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			err = f.Close()
		}
	}
	if err == nil {
		file := &lumberjack.Logger{Filename: logFile, MaxSize: maxSizeMB, MaxAge: maxAgeDays, Compress: true}
		handlers = append(handlers, &handler{out: file, level: fileLevel, mu: &sync.Mutex{}})
	}
	slog.SetDefault(slog.New(slog.NewMultiHandler(handlers...)))
	if err != nil {
		slog.Warn("cannot write the log file", "path", logFile, "error", err)
	}
}

func (h *handler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *handler) Handle(_ context.Context, r slog.Record) error {
	name := r.Level.String()
	if r.Level == slog.LevelWarn {
		name = "WARNING"
	}
	line := fmt.Sprintf("%s | %-8s | %s%s", r.Time.Format("2006-01-02 15:04:05.000"), name, r.Message, h.fields)
	r.Attrs(func(a slog.Attr) bool {
		line += h.field(a)
		return true
	})

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.out, line+"\n")
	return err
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	with := *h
	for _, a := range attrs {
		with.fields += h.field(a)
	}
	return &with
}

func (h *handler) WithGroup(name string) slog.Handler {
	with := *h
	with.prefix += name + "."
	return &with
}

func (h *handler) field(a slog.Attr) string {
	value := a.Value.Resolve().String()
	if strings.ContainsAny(value, "|\n\r\"") {
		value = strconv.Quote(value)
	}
	return " | " + h.prefix + a.Key + "=" + value
}
