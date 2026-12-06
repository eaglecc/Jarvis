package wails

import (
	"log/slog"
	"strings"

	"jarvis/internal/domain"
)

type FrontendFailureInput struct {
	Window string `json:"window"`
	Kind   string `json:"kind"`
}

type FrontendEventInput struct {
	Kind string `json:"kind"`
}

type DiagnosticsFacade struct {
	logger *slog.Logger
}

func NewDiagnosticsFacade(logger *slog.Logger) *DiagnosticsFacade {
	return &DiagnosticsFacade{logger: logger}
}

// ReportFrontendFailure records a fixed frontend failure category without accepting
// error messages, stacks, component props or conversation content.
func (f *DiagnosticsFacade) ReportFrontendFailure(input FrontendFailureInput) error {
	window, windowOK := normalizeFrontendWindow(input.Window)
	kind, kindOK := normalizeFrontendFailureKind(input.Kind)
	if !windowOK || !kindOK {
		return domain.NewError(
			domain.CodeInvalidConfig,
			"前端诊断标识无效",
			false,
			nil,
		)
	}

	f.logger.Error(
		"frontend failure",
		"window", window,
		"kind", kind,
	)
	return nil
}

func (f *DiagnosticsFacade) ReportFrontendEvent(input FrontendEventInput) error {
	kind := strings.TrimSpace(input.Kind)
	switch kind {
	case "pet_long_press":
	default:
		return domain.NewError(
			domain.CodeInvalidConfig,
			"前端事件标识无效",
			false,
			nil,
		)
	}

	f.logger.Info("frontend event", "kind", kind)
	return nil
}

func normalizeFrontendWindow(value string) (string, bool) {
	switch strings.TrimSpace(value) {
	case "pet":
		return "pet", true
	case "chat":
		return "chat", true
	case "settings":
		return "settings", true
	default:
		return "", false
	}
}

func normalizeFrontendFailureKind(value string) (string, bool) {
	switch strings.TrimSpace(value) {
	case "render_error":
		return "render_error", true
	case "unhandled_error":
		return "unhandled_error", true
	case "unhandled_rejection":
		return "unhandled_rejection", true
	default:
		return "", false
	}
}
