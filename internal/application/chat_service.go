package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"jarvis/internal/domain"
	"jarvis/internal/ports"
)

var ErrChatBusy = errors.New("Jarvis 正在回复上一条消息")

type ChatService struct {
	providers ports.ChatProviderResolver
	events    ports.EventPublisher

	mu      sync.Mutex
	active  map[string]context.CancelFunc
	started bool
}

func NewChatService(providers ports.ChatProviderResolver, events ports.EventPublisher) *ChatService {
	return &ChatService{
		providers: providers,
		events:    events,
		active:    make(map[string]context.CancelFunc),
	}
}

func (s *ChatService) StartChat(prompt string) (string, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return "", errors.New("消息不能为空")
	}
	if utf8.RuneCountInString(prompt) > 12000 {
		return "", errors.New("消息过长，请缩短后再发送")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started {
		return "", ErrChatBusy
	}

	requestID, err := newRequestID()
	if err != nil {
		return "", fmt.Errorf("创建对话请求失败: %w", err)
	}

	provider, err := s.providers.ResolveChatProvider(context.Background())
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.active[requestID] = cancel
	s.started = true

	go s.run(ctx, requestID, prompt, provider)
	return requestID, nil
}

func (s *ChatService) CancelChat(requestID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cancel, ok := s.active[requestID]
	if !ok {
		return nil
	}
	cancel()
	return nil
}

func (s *ChatService) Shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, cancel := range s.active {
		cancel()
	}
}

func (s *ChatService) run(
	ctx context.Context,
	requestID string,
	prompt string,
	provider ports.ChatProvider,
) {
	s.events.PublishChat(domain.ChatEvent{
		ProtocolVersion: domain.ChatProtocolVersion,
		RequestID:       requestID,
		Type:            domain.ChatStarted,
	})
	s.events.PublishPetState(domain.PetThinking)

	speaking := false
	err := provider.StreamReply(ctx, prompt, func(delta string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !speaking {
			speaking = true
			s.events.PublishPetState(domain.PetSpeaking)
		}
		s.events.PublishChat(domain.ChatEvent{
			ProtocolVersion: domain.ChatProtocolVersion,
			RequestID:       requestID,
			Type:            domain.ChatDelta,
			Delta:           delta,
		})
		return nil
	})

	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		s.events.PublishChat(domain.ChatEvent{
			ProtocolVersion: domain.ChatProtocolVersion,
			RequestID:       requestID,
			Type:            domain.ChatCancelled,
		})
	case err != nil:
		appErr := domain.AsAppError(err)
		s.events.PublishChat(domain.ChatEvent{
			ProtocolVersion: domain.ChatProtocolVersion,
			RequestID:       requestID,
			Type:            domain.ChatFailed,
			Error: &domain.AppError{
				Code:      string(appErr.Code),
				Message:   appErr.Message,
				Retryable: appErr.Retryable,
			},
		})
	default:
		s.events.PublishChat(domain.ChatEvent{
			ProtocolVersion: domain.ChatProtocolVersion,
			RequestID:       requestID,
			Type:            domain.ChatCompleted,
		})
	}

	s.events.PublishPetState(domain.PetIdle)

	s.mu.Lock()
	delete(s.active, requestID)
	s.started = false
	s.mu.Unlock()
}

func newRequestID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}
