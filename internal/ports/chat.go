package ports

import (
	"context"

	"jarvis/internal/domain"
)

type ChatProvider interface {
	StreamReply(
		ctx context.Context,
		prompt string,
		emit func(delta string) error,
	) error
}

type EventPublisher interface {
	PublishChat(event domain.ChatEvent)
	PublishPetState(state domain.PetState)
}
