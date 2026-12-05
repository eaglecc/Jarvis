package wails

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"jarvis/internal/domain"
)

const (
	ChatEventName                = "jarvis:chat"
	PetStateEventName            = "jarvis:pet-state"
	ConversationClearedEventName = "jarvis:conversation-cleared"
)

func init() {
	application.RegisterEvent[domain.ChatEvent](ChatEventName)
	application.RegisterEvent[domain.PetStateEvent](PetStateEventName)
	application.RegisterEvent[struct{}](ConversationClearedEventName)
}

type EventPublisher struct {
	app *application.App
}

func NewEventPublisher(app *application.App) *EventPublisher {
	return &EventPublisher{app: app}
}

func (p *EventPublisher) PublishChat(event domain.ChatEvent) {
	p.app.Event.Emit(ChatEventName, event)
}

func (p *EventPublisher) PublishPetState(state domain.PetState) {
	p.app.Event.Emit(PetStateEventName, domain.PetStateEvent{State: state})
}

func (p *EventPublisher) PublishConversationCleared() {
	p.app.Event.Emit(ConversationClearedEventName, struct{}{})
}
