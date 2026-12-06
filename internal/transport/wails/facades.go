package wails

import (
	"context"

	"jarvis/internal/application"
	"jarvis/internal/domain"
)

type ChatFacade struct {
	service *application.ChatService
}

type StartChatInput struct {
	RequestID          string `json:"requestId"`
	UserMessageID      string `json:"userMessageId"`
	AssistantMessageID string `json:"assistantMessageId"`
	Prompt             string `json:"prompt"`
}

type ChatMessageView struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	Status    string `json:"status"`
	ErrorCode string `json:"errorCode,omitempty"`
	CreatedAt string `json:"createdAt"`
}

type ChatSnapshot struct {
	Messages []ChatMessageView `json:"messages"`
}

func NewChatFacade(service *application.ChatService) *ChatFacade {
	return &ChatFacade{service: service}
}

// StartChat begins one streamed assistant response and returns its request ID.
func (f *ChatFacade) StartChat(input StartChatInput) (string, error) {
	return f.service.StartChat(application.StartChatInput{
		RequestID:          input.RequestID,
		UserMessageID:      input.UserMessageID,
		AssistantMessageID: input.AssistantMessageID,
		Prompt:             input.Prompt,
	})
}

// CancelChat stops the active response if the request ID is still running.
func (f *ChatFacade) CancelChat(requestID string) error {
	return f.service.CancelChat(requestID)
}

func (f *ChatFacade) GetSnapshot() (ChatSnapshot, error) {
	messages, err := f.service.GetSnapshot(context.Background())
	if err != nil {
		return ChatSnapshot{}, err
	}
	views := make([]ChatMessageView, 0, len(messages))
	for _, message := range messages {
		views = append(views, ChatMessageView{
			ID:        message.ID,
			Role:      string(message.Role),
			Content:   message.Content,
			Status:    string(message.Status),
			ErrorCode: message.ErrorCode,
			CreatedAt: message.CreatedAt,
		})
	}
	return ChatSnapshot{Messages: views}, nil
}

func (f *ChatFacade) ClearConversation() error {
	return f.service.ClearConversation(context.Background())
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

// BeginPetDrag starts native window dragging while the pet pointer is held down.
func (f *WindowFacade) BeginPetDrag() error {
	return f.service.BeginPetDrag()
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
