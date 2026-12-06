package logging

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	defaultMaxLogBytes int64 = 2 * 1024 * 1024
	logFileName              = "jarvis.log"
)

type FileLogger struct {
	logger       *slog.Logger
	systemLogger *slog.Logger
	writer       *rotatingWriter
	path         string
}

func NewDefault() (*FileLogger, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("resolve local app data directory: %w", err)
	}

	logDir := filepath.Join(cacheDir, "Jarvis", "logs")
	if override := strings.TrimSpace(os.Getenv("JARVIS_LOG_DIR")); override != "" {
		logDir = override
	}
	return New(filepath.Join(logDir, logFileName), defaultMaxLogBytes)
}

func New(path string, maxBytes int64) (*FileLogger, error) {
	if maxBytes <= 0 {
		return nil, errors.New("log size limit must be positive")
	}
	writer, err := openRotatingWriter(path, maxBytes)
	if err != nil {
		return nil, err
	}

	logger := newLogger(writer, slog.LevelInfo)
	return &FileLogger{
		logger:       logger,
		systemLogger: newLogger(writer, slog.LevelWarn),
		writer:       writer,
		path:         path,
	}, nil
}

func (l *FileLogger) Logger() *slog.Logger {
	return l.logger
}

func (l *FileLogger) SystemLogger() *slog.Logger {
	return l.systemLogger
}

func (l *FileLogger) Path() string {
	return l.path
}

func (l *FileLogger) Close() error {
	if l == nil || l.writer == nil {
		return nil
	}
	return l.writer.Close()
}

func newLogger(destination io.Writer, level slog.Level) *slog.Logger {
	handler := slog.NewJSONHandler(
		&redactingWriter{destination: destination},
		&slog.HandlerOptions{Level: level},
	)
	return slog.New(handler)
}

type redactingWriter struct {
	destination io.Writer
}

func (w *redactingWriter) Write(data []byte) (int, error) {
	redacted := []byte(Redact(string(data)))
	if _, err := w.destination.Write(redacted); err != nil {
		return 0, err
	}
	return len(data), nil
}

type rotatingWriter struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	file     *os.File
	size     int64
}

func openRotatingWriter(path string, maxBytes int64) (*rotatingWriter, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}
	writer := &rotatingWriter{
		path:     path,
		maxBytes: maxBytes,
	}
	if err := writer.openLocked(); err != nil {
		return nil, err
	}
	if writer.size > maxBytes {
		if err := writer.rotateLocked(); err != nil {
			_ = writer.Close()
			return nil, err
		}
	}
	return writer, nil
}

func (w *rotatingWriter) Write(data []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		return 0, errors.New("log file is closed")
	}
	if w.size > 0 && w.size+int64(len(data)) > w.maxBytes {
		if err := w.rotateLocked(); err != nil {
			return 0, err
		}
	}

	written, err := w.file.Write(data)
	w.size += int64(written)
	return written, err
}

func (w *rotatingWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}

func (w *rotatingWriter) openLocked() error {
	file, err := os.OpenFile(w.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return fmt.Errorf("inspect log file: %w", err)
	}
	w.file = file
	w.size = info.Size()
	return nil
}

func (w *rotatingWriter) rotateLocked() error {
	if w.file != nil {
		if err := w.file.Close(); err != nil {
			return fmt.Errorf("close log file before rotation: %w", err)
		}
		w.file = nil
	}

	backupPath := w.path + ".1"
	if err := os.Remove(backupPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		_ = w.openLocked()
		return fmt.Errorf("remove expired log backup: %w", err)
	}
	if err := os.Rename(w.path, backupPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		_ = w.openLocked()
		return fmt.Errorf("rotate log file: %w", err)
	}
	if err := w.openLocked(); err != nil {
		return err
	}
	return nil
}
