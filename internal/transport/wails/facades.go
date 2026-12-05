package wails

import (
	"context"

	"jarvis/internal/application"
	"jarvis/internal/domain"
)

type ChatFacade struct {
	service *application.ChatService
}

func NewChatFacade(service *application.ChatService) *ChatFacade {
	return &ChatFacade{service: service}
}

// StartChat begins one streamed assistant response and returns its request ID.
func (f *ChatFacade) StartChat(prompt string) (string, error) {
	return f.service.StartChat(prompt)
}

// CancelChat stops the active response if the request ID is still running.
func (f *ChatFacade) CancelChat(requestID string) error {
	return f.service.CancelChat(requestID)
}

type WindowFacade struct {
	service *application.WindowService
}

func NewWindowFacade(service *application.WindowService) *WindowFacade {
	return &WindowFacade{service: service}
}

func (f *WindowFacade) OpenChat() error {
	return f.service.ShowChat()
}

func (f *WindowFacade) OpenSettings() error {
	return f.service.ShowSettings()
}

type SettingsView struct {
	BaseURL    string `json:"baseUrl"`
	Model      string `json:"model"`
	HasAPIKey  bool   `json:"hasApiKey"`
	Configured bool   `json:"configured"`
}

type SaveProviderInput struct {
	BaseURL     string `json:"baseUrl"`
	Model       string `json:"model"`
	APIKey      string `json:"apiKey"`
	ClearAPIKey bool   `json:"clearApiKey"`
}

type SettingsFacade struct {
	service *application.SettingsService
}

func NewSettingsFacade(service *application.SettingsService) *SettingsFacade {
	return &SettingsFacade{service: service}
}

func (f *SettingsFacade) Get() (SettingsView, error) {
	snapshot, err := f.service.Get(context.Background())
	if err != nil {
		return SettingsView{}, err
	}
	return toSettingsView(snapshot), nil
}

func (f *SettingsFacade) SaveProvider(input SaveProviderInput) (SettingsView, error) {
	snapshot, err := f.service.SaveProvider(context.Background(), domain.SaveProviderInput{
		BaseURL:     input.BaseURL,
		Model:       input.Model,
		APIKey:      input.APIKey,
		ClearAPIKey: input.ClearAPIKey,
	})
	if err != nil {
		return SettingsView{}, err
	}
	return toSettingsView(snapshot), nil
}

func (f *SettingsFacade) DeleteAPIKey() error {
	return f.service.DeleteAPIKey(context.Background())
}

func toSettingsView(snapshot domain.SettingsSnapshot) SettingsView {
	return SettingsView{
		BaseURL:    snapshot.Profile.BaseURL,
		Model:      snapshot.Profile.Model,
		HasAPIKey:  snapshot.HasAPIKey,
		Configured: snapshot.Configured,
	}
}
