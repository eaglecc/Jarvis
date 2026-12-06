package application

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"jarvis/internal/domain"
	"jarvis/internal/ports"
)

const (
	recentContextMessageLimit = 80
	maxContextRunes           = 48_000
	persistenceTimeout        = 5 * time.Second
)

var ErrChatBusy = errors.New("Jarvis 正在回复上一条消息")

type StartChatInput struct {
	RequestID          string
	UserMessageID      string
	AssistantMessageID string
	Prompt             string
}

type ChatService struct {
	conversation domain.Conversation
	providers    ports.ChatProviderResolver
	repository   ports.ConversationRepository
	events       ports.EventPublisher

	mu       sync.Mutex
	active   map[string]context.CancelFunc
	started  bool
	clearing bool
	wg       sync.WaitGroup
}

func NewChatService(
	conversation domain.Conversation,
	providers ports.ChatProviderResolver,
	repository ports.ConversationRepository,
	events ports.EventPublisher,
) *ChatService {
	return &ChatService{
		conversation: conversation,
		providers:    providers,
		repository:   repository,
		events:       events,
		active:       make(map[string]context.CancelFunc),
	}
}

func (s *ChatService) StartChat(input StartChatInput) (string, error) {
	prompt := strings.TrimSpace(input.Prompt)
	if err := domain.ValidateMessageContent(prompt); err != nil {
		return "", err
	}
	for _, id := range []string{input.RequestID, input.UserMessageID, input.AssistantMessageID} {
		if err := domain.ValidateMessageID(id); err != nil {
			return "", err
		}
	}
	if input.UserMessageID == input.AssistantMessageID {
		return "", domain.NewError(domain.CodeInvalidConfig, "消息标识不能重复", false, nil)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.clearing {
		return "", errors.New("正在清空会话，请稍后再试")
	}
	if s.started {
		return "", ErrChatBusy
	}

	provider, err := s.providers.ResolveChatProvider(context.Background())
	if err != nil {
		return "", err
	}

	userMessage := domain.Message{
		ID:                input.UserMessageID,
		Role:              domain.MessageRoleUser,
		Content:           prompt,
		RequestID:         input.RequestID,
		ProviderProfileID: domain.DefaultProviderProfileID,
	}
	assistantMessage := domain.Message{
		ID:                input.AssistantMessageID,
		Role:              domain.MessageRoleAssistant,
		RequestID:         input.RequestID,
		ProviderProfileID: domain.DefaultProviderProfileID,
	}

	savedUser, savedAssistant, err := s.repository.StartTurn(
		context.Background(),
		s.conversation.ID,
		userMessage,
		assistantMessage,
	)
	if err != nil {
		return "", domain.NewError(domain.CodeStorage, "保存对话消息失败", true, err)
	}

	contextMessages, err := s.repository.RecentContextMessages(
		context.Background(),
		s.conversation.ID,
		recentContextMessageLimit,
	)
	if err != nil {
		s.failTurnAfterStart(savedAssistant.ID, domain.CodeStorage)
		return "", domain.NewError(domain.CodeStorage, "读取对话历史失败", true, err)
	}
	contextMessages = trimContext(contextMessages, maxContextRunes)

	requestContext, cancel := context.WithCancel(context.Background())
	s.active[input.RequestID] = cancel
	s.started = true
	s.wg.Add(1)

	_ = savedUser
	go s.run(requestContext, input.RequestID, savedAssistant, contextMessages, provider)
	return input.RequestID, nil
}

func (s *ChatService) CancelChat(requestID string) error {
	s.mu.Lock()
	cancel, ok := s.active[requestID]
	s.mu.Unlock()
	if ok {
		cancel()
	}
	return nil
}

func (s *ChatService) GetSnapshot(ctx context.Context) ([]domain.Message, error) {
	messages, err := s.repository.ListMessages(ctx, s.conversation.ID)
	if err != nil {
		return nil, domain.NewError(domain.CodeStorage, "读取对话历史失败", true, err)
	}
	return messages, nil
}

func (s *ChatService) ClearConversation(ctx context.Context) error {
	s.mu.Lock()
	s.clearing = true
	for _, cancel := range s.active {
		cancel()
	}
	s.mu.Unlock()

	s.wg.Wait()

	err := s.repository.ClearConversation(ctx, s.conversation.ID)
	s.mu.Lock()
	s.clearing = false
	s.mu.Unlock()
	if err != nil {
		return domain.NewError(domain.CodeStorage, "清空对话失败", true, err)
	}
	s.events.PublishConversationCleared()
	return nil
}

func (s *ChatService) Shutdown() {
	s.mu.Lock()
	for _, cancel := range s.active {
		cancel()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

func (s *ChatService) run(
	ctx context.Context,
	requestID string,
	assistantMessage domain.Message,
	contextMessages []domain.Message,
	provider ports.ChatProvider,
) {
	defer s.wg.Done()
	defer func() {
		s.mu.Lock()
		delete(s.active, requestID)
		s.started = false
		s.mu.Unlock()
		s.events.PublishPetState(domain.PetIdle)
	}()

	s.events.PublishChat(domain.ChatEvent{
		ProtocolVersion: domain.ChatProtocolVersion,
		RequestID:       requestID,
		Type:            domain.ChatStarted,
	})
	s.events.PublishPetState(domain.PetThinking)

	var content strings.Builder
	status := domain.MessageStatusCompleted
	errorCode := ""
	speaking := false
	err := provider.StreamReply(ctx, contextMessages, func(delta string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		content.WriteString(delta)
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

	var terminalEvent domain.ChatEvent
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		status = domain.MessageStatusCancelled
		terminalEvent = domain.ChatEvent{
			ProtocolVersion: domain.ChatProtocolVersion,
			RequestID:       requestID,
			Type:            domain.ChatCancelled,
		}
	case err != nil:
		status = domain.MessageStatusFailed
		appErr := domain.AsAppError(err)
		errorCode = string(appErr.Code)
		terminalEvent = domain.ChatEvent{
			ProtocolVersion: domain.ChatProtocolVersion,
			RequestID:       requestID,
			Type:            domain.ChatFailed,
			Error: &domain.AppError{
				Code:      string(appErr.Code),
				Message:   appErr.Message,
				Retryable: appErr.Retryable,
			},
		}
	default:
		terminalEvent = domain.ChatEvent{
			ProtocolVersion: domain.ChatProtocolVersion,
			RequestID:       requestID,
			Type:            domain.ChatCompleted,
		}
	}

	persistContext, cancel := context.WithTimeout(context.Background(), persistenceTimeout)
	defer cancel()
	if persistenceError := s.repository.SaveAssistantResult(
		persistContext,
		s.conversation.ID,
		assistantMessage.ID,
		content.String(),
		status,
		errorCode,
	); persistenceError != nil {
		slog.Error(
			"save assistant result",
			"request_id", requestID,
			"error", persistenceError,
		)
		terminalEvent = domain.ChatEvent{
			ProtocolVersion: domain.ChatProtocolVersion,
			RequestID:       requestID,
			Type:            domain.ChatFailed,
			Error: &domain.AppError{
				Code:      string(domain.CodeStorage),
				Message:   "回复已生成，但写入本地历史失败",
				Retryable: true,
			},
		}
	}

	s.events.PublishChat(terminalEvent)
}

func (s *ChatService) failTurnAfterStart(assistantMessageID string, code domain.ErrorCode) {
	ctx, cancel := context.WithTimeout(context.Background(), persistenceTimeout)
	defer cancel()
	_ = s.repository.SaveAssistantResult(
		ctx,
		s.conversation.ID,
		assistantMessageID,
		"",
		domain.MessageStatusFailed,
		string(code),
	)
}

func trimContext(messages []domain.Message, maxCharacters int) []domain.Message {
	total := 0
	first := len(messages)
	for index := len(messages) - 1; index >= 0; index-- {
		size := utf8.RuneCountInString(messages[index].Content)
		if total+size > maxCharacters && first < len(messages) {
			break
		}
		total += size
		first = index
	}
	return append([]domain.Message(nil), messages[first:]...)
}
