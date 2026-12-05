package application

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"jarvis/internal/adapters/llm"
	settingsstorage "jarvis/internal/adapters/storage/settings"
	"jarvis/internal/domain"
)

func TestConfiguredLocalProviderStreamsThroughSettingsService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/v1/chat/completions" {
			t.Errorf("path = %q", request.URL.Path)
		}
		writer.Header().Set("Content-Type", "text/event-stream")
		writer.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(writer, "data: {\"choices\":[{\"delta\":{\"content\":\"真实\"}}]}\n\n")
		_, _ = fmt.Fprint(writer, "data: {\"choices\":[{\"delta\":{\"content\":\"链路\"}}]}\n\n")
		_, _ = fmt.Fprint(writer, "data: [DONE]\n\n")
	}))
	defer server.Close()

	repository := settingsstorage.NewJSONRepository(filepath.Join(t.TempDir(), "settings.json"))
	service := NewSettingsService(
		repository,
		newMemorySecretStore(),
		llm.NewProviderFactory(),
	)

	if _, err := service.SaveProvider(context.Background(), domain.SaveProviderInput{
		BaseURL: server.URL + "/v1",
		Model:   "local-test-model",
	}); err != nil {
		t.Fatalf("SaveProvider() error = %v", err)
	}

	provider, err := service.ResolveChatProvider(context.Background())
	if err != nil {
		t.Fatalf("ResolveChatProvider() error = %v", err)
	}

	var chunks []string
	if err := provider.StreamReply(context.Background(), []domain.Message{{
		Role:    domain.MessageRoleUser,
		Content: "测试",
	}}, func(delta string) error {
		chunks = append(chunks, delta)
		return nil
	}); err != nil {
		t.Fatalf("StreamReply() error = %v", err)
	}
	if got := strings.Join(chunks, ""); got != "真实链路" {
		t.Fatalf("streamed content = %q", got)
	}
}
