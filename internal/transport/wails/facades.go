package wails

import "jarvis/internal/application"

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
