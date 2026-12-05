package ports

import (
	"context"

	"jarvis/internal/domain"
)

type ChatProvider interface {
	StreamReply(
		ctx context.Context,
		messages []domain.Message,
		emit func(delta string) error,
	) error
}

type ChatProviderFactory interface {
	New(profile domain.ProviderProfile, apiKey string) ChatProvider
}

type ChatProviderResolver interface {
	ResolveChatProvider(ctx context.Context) (ChatProvider, error)
}

type EventPublisher interface {
	PublishChat(event domain.ChatEvent)
	PublishPetState(state domain.PetState)
	PublishConversationCleared()
}
