package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewDefaultUsesConfiguredLogDirectory(t *testing.T) {
	logDir := t.TempDir()
	t.Setenv("JARVIS_LOG_DIR", logDir)

	logger, err := NewDefault()
	if err != nil {
		t.Fatalf("NewDefault() error = %v", err)
	}
	logger.Logger().Info("started", "request_id", "request-1")
	if err := logger.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	expectedPath := filepath.Join(logDir, logFileName)
	if logger.Path() != expectedPath {
		t.Fatalf("Path() = %q, want %q", logger.Path(), expectedPath)
	}
	data, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !strings.Contains(string(data), `"request_id":"request-1"`) {
		t.Fatalf("log file does not contain structured fields: %s", data)
	}
}

func TestFileLoggerRedactsCredentialsAndRotates(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "logs", "jarvis.log")
	logger, err := New(logPath, 120)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	logger.Logger().Error(
		"request failed",
		"authorization", "Bearer sk-test-secret-12345678",
		"apiKey", "another-secret-value",
	)
	logger.Logger().Info("force the sensitive record into the backup file")
	if err := logger.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	if _, err := os.Stat(logPath + ".1"); err != nil {
		t.Fatalf("rotated log backup was not created: %v", err)
	}
	combined := readLogFiles(t, logPath)
	for _, secret := range []string{
		"sk-test-secret-12345678",
		"another-secret-value",
	} {
		if strings.Contains(combined, secret) {
			t.Fatalf("log contains credential %q: %s", secret, combined)
		}
	}
	if !strings.Contains(combined, "[REDACTED]") {
		t.Fatalf("log does not contain redaction marker: %s", combined)
	}
}

func TestSystemLoggerOnlyWritesWarningsAndErrors(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "logs", "jarvis.log")
	logger, err := New(logPath, defaultMaxLogBytes)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	logger.SystemLogger().Info("asset request noise")
	logger.SystemLogger().Warn("runtime warning")
	if err := logger.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if strings.Contains(string(data), "asset request noise") {
		t.Fatalf("system logger wrote INFO noise: %s", data)
	}
	if !strings.Contains(string(data), "runtime warning") {
		t.Fatalf("system logger did not write WARN record: %s", data)
	}
}

func readLogFiles(t *testing.T, logPath string) string {
	t.Helper()
	var combined strings.Builder
	for _, path := range []string{logPath, logPath + ".1"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile(%q) error = %v", path, err)
		}
		combined.Write(data)
	}
	return combined.String()
}
