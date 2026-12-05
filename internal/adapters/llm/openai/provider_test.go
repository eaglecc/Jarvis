package openai

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"jarvis/internal/domain"
)

func TestProviderStreamsOpenAICompatibleSSE(t *testing.T) {
	const apiKey = "test-secret-value"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/v1/chat/completions" {
			t.Errorf("path = %q", request.URL.Path)
		}
		if got := request.Header.Get("Authorization"); got != "Bearer "+apiKey {
			t.Errorf("authorization header = %q", got)
		}

		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		if !strings.Contains(string(body), `"stream":true`) {
			t.Errorf("request did not enable streaming: %s", body)
		}
		if !strings.Contains(string(body), `"model":"test-model"`) {
			t.Errorf("request did not include model: %s", body)
		}

		writer.Header().Set("Content-Type", "text/event-stream")
		writer.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(writer, "data: {\"choices\":[{\"delta\":{\"content\":\"你\"}}]}\n\n")
		_, _ = fmt.Fprint(writer, "data: {\"choices\":[{\"delta\":{\"content\":\"好\"}}]}\n\n")
		_, _ = fmt.Fprint(writer, "data: [DONE]\n\n")
	}))
	defer server.Close()

	provider := NewProviderWithClient(domain.ProviderProfile{
		BaseURL: server.URL + "/v1",
		Model:   "test-model",
	}, apiKey, server.Client())

	var chunks []string
	err := provider.StreamReply(context.Background(), []domain.Message{{
		Role:    domain.MessageRoleUser,
		Content: "你好",
	}}, func(delta string) error {
		chunks = append(chunks, delta)
		return nil
	})
	if err != nil {
		t.Fatalf("StreamReply() error = %v", err)
	}
	if got := strings.Join(chunks, ""); got != "你好" {
		t.Fatalf("streamed content = %q, want 你好", got)
	}
}

func TestProviderMapsAuthenticationFailureWithoutLeakingKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		http.Error(writer, "invalid token", http.StatusUnauthorized)
	}))
	defer server.Close()

	const apiKey = "very-secret-key"
	provider := NewProviderWithClient(domain.ProviderProfile{
		BaseURL: server.URL + "/v1",
		Model:   "test-model",
	}, apiKey, server.Client())

	err := provider.StreamReply(context.Background(), []domain.Message{{
		Role:    domain.MessageRoleUser,
		Content: "你好",
	}}, func(string) error { return nil })
	appErr := domain.AsAppError(err)
	if appErr.Code != domain.CodeAuthentication {
		t.Fatalf("error code = %q, want %q", appErr.Code, domain.CodeAuthentication)
	}
	if strings.Contains(appErr.Message, apiKey) {
		t.Fatal("error message contains the API key")
	}
}

func TestProviderCancellationInterruptsStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/event-stream")
		writer.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(writer, "data: {\"choices\":[{\"delta\":{\"content\":\"部分\"}}]}\n\n")
		if flusher, ok := writer.(http.Flusher); ok {
			flusher.Flush()
		}
		<-request.Context().Done()
	}))
	defer server.Close()

	provider := NewProviderWithClient(domain.ProviderProfile{
		BaseURL: server.URL + "/v1",
		Model:   "test-model",
	}, "", server.Client())

	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		finished <- provider.StreamReply(ctx, []domain.Message{{
			Role:    domain.MessageRoleUser,
			Content: "缓慢回答",
		}}, func(string) error {
			select {
			case <-started:
			default:
				close(started)
			}
			return nil
		})
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for first streamed chunk")
	}
	cancel()

	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("StreamReply() error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for cancellation")
	}
}
