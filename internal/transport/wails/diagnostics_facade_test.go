package wails

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestDiagnosticsFacadeRecordsOnlyAllowedCategories(t *testing.T) {
	var output bytes.Buffer
	facade := NewDiagnosticsFacade(slog.New(slog.NewJSONHandler(&output, nil)))

	err := facade.ReportFrontendFailure(FrontendFailureInput{
		Window: "chat",
		Kind:   "render_error",
	})
	if err != nil {
		t.Fatalf("ReportFrontendFailure() error = %v", err)
	}

	logged := output.String()
	if !strings.Contains(logged, `"window":"chat"`) {
		t.Fatalf("log does not contain window category: %s", logged)
	}
	if !strings.Contains(logged, `"kind":"render_error"`) {
		t.Fatalf("log does not contain failure category: %s", logged)
	}
}

func TestDiagnosticsFacadeRejectsUnknownIdentifiers(t *testing.T) {
	var output bytes.Buffer
	facade := NewDiagnosticsFacade(slog.New(slog.NewJSONHandler(&output, nil)))

	err := facade.ReportFrontendFailure(FrontendFailureInput{
		Window: "chat",
		Kind:   "message: secret conversation text",
	})
	if err == nil {
		t.Fatal("ReportFrontendFailure() error = nil, want validation error")
	}
	if output.Len() != 0 {
		t.Fatalf("invalid report was logged: %s", output.String())
	}
}

func TestDiagnosticsFacadeRecordsPetLongPress(t *testing.T) {
	var output bytes.Buffer
	facade := NewDiagnosticsFacade(slog.New(slog.NewJSONHandler(&output, nil)))

	if err := facade.ReportFrontendEvent(FrontendEventInput{Kind: "pet_long_press"}); err != nil {
		t.Fatalf("ReportFrontendEvent() error = %v", err)
	}
	logged := output.String()
	if !strings.Contains(logged, `"kind":"pet_long_press"`) {
		t.Fatalf("log does not contain pet long press event: %s", logged)
	}
	if err := facade.ReportFrontendEvent(FrontendEventInput{Kind: "message content"}); err == nil {
		t.Fatal("ReportFrontendEvent() accepted an unknown event")
	}
}
