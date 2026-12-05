package application

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	settingsstorage "jarvis/internal/adapters/storage/settings"
	"jarvis/internal/domain"
	"jarvis/internal/ports"
)

type memorySecretStore struct {
	keys map[string]string
}

func newMemorySecretStore() *memorySecretStore {
	return &memorySecretStore{keys: make(map[string]string)}
}

func (s *memorySecretStore) SaveAPIKey(profileID string, key string) error {
	s.keys[profileID] = key
	return nil
}

func (s *memorySecretStore) LoadAPIKey(profileID string) (string, error) {
	key, ok := s.keys[profileID]
	if !ok {
		return "", errors.New("not found")
	}
	return key, nil
}

func (s *memorySecretStore) HasAPIKey(profileID string) (bool, error) {
	_, ok := s.keys[profileID]
	return ok, nil
}

func (s *memorySecretStore) DeleteAPIKey(profileID string) error {
	delete(s.keys, profileID)
	return nil
}

type captureFactory struct {
	profile domain.ProviderProfile
	key     string
}

func (f *captureFactory) New(
	profile domain.ProviderProfile,
	apiKey string,
) ports.ChatProvider {
	f.profile = profile
	f.key = apiKey
	return &scriptedProvider{}
}

func TestSettingsServicePersistsProfileAndResolvesSecret(t *testing.T) {
	settingsPath := filepath.Join(t.TempDir(), "settings.json")
	repository := settingsJSONRepository(t, settingsPath)
	secrets := newMemorySecretStore()
	factory := &captureFactory{}
	service := NewSettingsService(repository, secrets, factory)

	snapshot, err := service.SaveProvider(context.Background(), domain.SaveProviderInput{
		BaseURL: "https://example.com/v1/",
		Model:   "example-model",
		APIKey:  "test-only-secret",
	})
	if err != nil {
		t.Fatalf("SaveProvider() error = %v", err)
	}
	if !snapshot.Configured || !snapshot.HasAPIKey {
		t.Fatalf("unexpected snapshot: %+v", snapshot)
	}
	if snapshot.Profile.BaseURL != "https://example.com/v1" {
		t.Fatalf("normalized base URL = %q", snapshot.Profile.BaseURL)
	}

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("read settings file: %v", err)
	}
	if strings.Contains(string(data), "test-only-secret") {
		t.Fatal("API key was written to the non-secret settings file")
	}

	provider, err := service.ResolveChatProvider(context.Background())
	if err != nil {
		t.Fatalf("ResolveChatProvider() error = %v", err)
	}
	if provider == nil {
		t.Fatal("ResolveChatProvider() returned nil")
	}
	if factory.profile.Model != "example-model" || factory.key != "test-only-secret" {
		t.Fatalf("resolved provider = %+v key=%q", factory.profile, factory.key)
	}
}

func TestSettingsServiceAllowsLoopbackWithoutAPIKey(t *testing.T) {
	repository := settingsJSONRepository(t, filepath.Join(t.TempDir(), "settings.json"))
	service := NewSettingsService(repository, newMemorySecretStore(), &captureFactory{})

	snapshot, err := service.SaveProvider(context.Background(), domain.SaveProviderInput{
		BaseURL: "http://127.0.0.1:11434/v1",
		Model:   "local-model",
	})
	if err != nil {
		t.Fatalf("SaveProvider() error = %v", err)
	}
	if !snapshot.Configured || snapshot.HasAPIKey {
		t.Fatalf("unexpected snapshot: %+v", snapshot)
	}
}

func TestSettingsServiceRejectsRemoteHTTP(t *testing.T) {
	repository := settingsJSONRepository(t, filepath.Join(t.TempDir(), "settings.json"))
	service := NewSettingsService(repository, newMemorySecretStore(), &captureFactory{})

	_, err := service.SaveProvider(context.Background(), domain.SaveProviderInput{
		BaseURL: "http://example.com/v1",
		Model:   "remote-model",
		APIKey:  "test",
	})
	appErr := domain.AsAppError(err)
	if appErr.Code != domain.CodeInvalidConfig {
		t.Fatalf("error code = %q, want %q", appErr.Code, domain.CodeInvalidConfig)
	}
}

func TestSettingsServiceReportsMissingConfiguration(t *testing.T) {
	repository := settingsJSONRepository(t, filepath.Join(t.TempDir(), "settings.json"))
	service := NewSettingsService(repository, newMemorySecretStore(), &captureFactory{})

	_, err := service.ResolveChatProvider(context.Background())
	appErr := domain.AsAppError(err)
	if appErr.Code != domain.CodeNotConfigured {
		t.Fatalf("error code = %q, want %q", appErr.Code, domain.CodeNotConfigured)
	}
}

func settingsJSONRepository(t *testing.T, path string) ports.SettingsRepository {
	t.Helper()
	return settingsstorage.NewJSONRepository(path)
}
