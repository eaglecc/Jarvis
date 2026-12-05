package ports

import (
	"context"

	"jarvis/internal/domain"
)

type ConversationRepository interface {
	Initialize(ctx context.Context) (domain.Conversation, error)
	StartTurn(
		ctx context.Context,
		conversationID string,
		user domain.Message,
		assistant domain.Message,
	) (domain.Message, domain.Message, error)
	SaveAssistantResult(
		ctx context.Context,
		conversationID string,
		messageID string,
		content string,
		status domain.MessageStatus,
		errorCode string,
	) error
	ListMessages(ctx context.Context, conversationID string) ([]domain.Message, error)
	RecentContextMessages(
		ctx context.Context,
		conversationID string,
		limit int,
	) ([]domain.Message, error)
	ClearConversation(ctx context.Context, conversationID string) error
	Close() error
}

type WindowStateStore interface {
	LoadWindowPosition(ctx context.Context) (domain.WindowPosition, bool, error)
	SaveWindowPosition(ctx context.Context, position domain.WindowPosition) error
}
