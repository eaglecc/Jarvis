package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"jarvis/internal/domain"
	"jarvis/internal/ports"
)

var testIDCounter atomic.Int64

type scriptedProvider struct {
	chunks       []string
	blockAfter   bool
	emitted      chan struct{}
	seenMessages []domain.Message
}

func (p *scriptedProvider) StreamReply(
	ctx context.Context,
	messages []domain.Message,
	emit func(delta string) error,
) error {
	p.seenMessages = append([]domain.Message(nil), messages...)
	for index, chunk := range p.chunks {
		if err := emit(chunk); err != nil {
			return err
		}
		if p.blockAfter && index == 0 {
			close(p.emitted)
			<-ctx.Done()
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Millisecond):
		}
	}
	return nil
}

type recordingPublisher struct {
	mu                  sync.Mutex
	chats               []domain.ChatEvent
	petStates           []domain.PetState
	terminalCh          chan domain.ChatEvent
	conversationCleared bool
}

type fixedProviderResolver struct {
	provider *scriptedProvider
	err      error
}

func (r *fixedProviderResolver) ResolveChatProvider(context.Context) (ports.ChatProvider, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.provider, nil
}

func newRecordingPublisher() *recordingPublisher {
	return &recordingPublisher{terminalCh: make(chan domain.ChatEvent, 1)}
}

func (p *recordingPublisher) PublishChat(event domain.ChatEvent) {
	p.mu.Lock()
	p.chats = append(p.chats, event)
	p.mu.Unlock()
	if event.Type == domain.ChatCompleted ||
		event.Type == domain.ChatCancelled ||
		event.Type == domain.ChatFailed {
		p.terminalCh <- event
	}
}

func (p *recordingPublisher) PublishPetState(state domain.PetState) {
	p.mu.Lock()
	p.petStates = append(p.petStates, state)
	p.mu.Unlock()
}

func (p *recordingPublisher) PublishConversationCleared() {
	p.mu.Lock()
	p.conversationCleared = true
	p.mu.Unlock()
}

func (p *recordingPublisher) snapshot() ([]domain.ChatEvent, []domain.PetState, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]domain.ChatEvent(nil), p.chats...),
		append([]domain.PetState(nil), p.petStates...),
		p.conversationCleared
}

type memoryConversationRepository struct {
	mu       sync.Mutex
	messages []domain.Message
	nextSeq  int64
}

func (r *memoryConversationRepository) Initialize(context.Context) (domain.Conversation, error) {
	return domain.Conversation{ID: domain.DefaultConversationID, Title: "Jarvis"}, nil
}

func (r *memoryConversationRepository) StartTurn(
	_ context.Context,
	conversationID string,
	user domain.Message,
	assistant domain.Message,
) (domain.Message, domain.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	user.ConversationID = conversationID
	user.Sequence = r.nextSeq + 1
	user.Status = domain.MessageStatusCompleted
	user.CreatedAt = now
	user.UpdatedAt = now
	assistant.ConversationID = conversationID
	assistant.Sequence = r.nextSeq + 2
	assistant.Status = domain.MessageStatusStreaming
	assistant.CreatedAt = now
	assistant.UpdatedAt = now
	r.nextSeq += 2
	r.messages = append(r.messages, user, assistant)
	return user, assistant, nil
}

func (r *memoryConversationRepository) SaveAssistantResult(
	_ context.Context,
	_ string,
	messageID string,
	content string,
	status domain.MessageStatus,
	errorCode string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for index := range r.messages {
		if r.messages[index].ID == messageID {
			r.messages[index].Content = content
			r.messages[index].Status = status
			r.messages[index].ErrorCode = errorCode
			return nil
		}
	}
	return fmt.Errorf("message %s not found", messageID)
}

func (r *memoryConversationRepository) ListMessages(
	_ context.Context,
	_ string,
) ([]domain.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]domain.Message(nil), r.messages...), nil
}

func (r *memoryConversationRepository) RecentContextMessages(
	_ context.Context,
	_ string,
	limit int,
) ([]domain.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]domain.Message, 0, limit)
	for index := len(r.messages) - 1; index >= 0 && len(result) < limit; index-- {
		status := r.messages[index].Status
		if status == domain.MessageStatusCompleted || status == domain.MessageStatusCancelled {
			result = append(result, r.messages[index])
		}
	}
	for left, right := 0, len(result)-1; left < right; left, right = left+1, right-1 {
		result[left], result[right] = result[right], result[left]
	}
	return result, nil
}

func (r *memoryConversationRepository) ClearConversation(context.Context, string) error {
	r.mu.Lock()
	r.messages = nil
	r.nextSeq = 0
	r.mu.Unlock()
	return nil
}

func (r *memoryConversationRepository) Close() error {
	return nil
}

func newTestChatService(
	provider *scriptedProvider,
) (*ChatService, *memoryConversationRepository, *recordingPublisher) {
	repository := &memoryConversationRepository{}
	publisher := newRecordingPublisher()
	service := NewChatService(
		domain.Conversation{ID: domain.DefaultConversationID},
		&fixedProviderResolver{provider: provider},
		repository,
		publisher,
	)
	return service, repository, publisher
}

func startInput(prompt string) StartChatInput {
	value := testIDCounter.Add(1)
	return StartChatInput{
		RequestID:          fmt.Sprintf("request-%d", value),
		UserMessageID:      fmt.Sprintf("user-%d", value),
		AssistantMessageID: fmt.Sprintf("assistant-%d", value),
		Prompt:             prompt,
	}
}

func waitForTerminal(t *testing.T, publisher *recordingPublisher) domain.ChatEvent {
	t.Helper()
	select {
	case terminal := <-publisher.terminalCh:
		return terminal
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for terminal event")
		return domain.ChatEvent{}
	}
}

func TestChatServiceStreamsPersistsAndBuildsContext(t *testing.T) {
	provider := &scriptedProvider{chunks: []string{"你", "好"}}
	service, repository, publisher := newTestChatService(provider)

	requestID, err := service.StartChat(startInput("你好"))
	if err != nil {
		t.Fatalf("StartChat() error = %v", err)
	}
	if requestID == "" {
		t.Fatal("StartChat() returned an empty request ID")
	}

	terminal := waitForTerminal(t, publisher)
	if terminal.Type != domain.ChatCompleted {
		t.Fatalf("terminal event = %q, want completed", terminal.Type)
	}
	if len(provider.seenMessages) != 1 || provider.seenMessages[0].Content != "你好" {
		t.Fatalf("provider context = %+v", provider.seenMessages)
	}

	messages, err := service.GetSnapshot(context.Background())
	if err != nil {
		t.Fatalf("GetSnapshot() error = %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("message count = %d, want 2", len(messages))
	}
	if messages[1].Content != "你好" || messages[1].Status != domain.MessageStatusCompleted {
		t.Fatalf("saved assistant = %+v", messages[1])
	}
	_ = repository

	chats, petStates, _ := publisher.snapshot()
	if len(chats) != 4 {
		t.Fatalf("chat event count = %d, want 4", len(chats))
	}
	wantStates := []domain.PetState{domain.PetThinking, domain.PetSpeaking, domain.PetIdle}
	if len(petStates) != len(wantStates) {
		t.Fatalf("pet state count = %d, want %d", len(petStates), len(wantStates))
	}
}

func TestChatServiceCancelsAndPersistsPartialContent(t *testing.T) {
	provider := &scriptedProvider{
		chunks:     []string{"部分"},
		blockAfter: true,
		emitted:    make(chan struct{}),
	}
	service, _, publisher := newTestChatService(provider)
	input := startInput("慢慢回答")

	requestID, err := service.StartChat(input)
	if err != nil {
		t.Fatalf("StartChat() error = %v", err)
	}
	<-provider.emitted
	if err := service.CancelChat(requestID); err != nil {
		t.Fatalf("CancelChat() error = %v", err)
	}

	terminal := waitForTerminal(t, publisher)
	if terminal.Type != domain.ChatCancelled {
		t.Fatalf("terminal event = %q, want cancelled", terminal.Type)
	}
	messages, err := service.GetSnapshot(context.Background())
	if err != nil {
		t.Fatalf("GetSnapshot() error = %v", err)
	}
	if messages[1].Status != domain.MessageStatusCancelled || messages[1].Content != "部分" {
		t.Fatalf("saved assistant = %+v", messages[1])
	}
}

func TestChatServiceRejectsEmptyAndBusyMessages(t *testing.T) {
	provider := &scriptedProvider{
		chunks:     []string{"等待"},
		blockAfter: true,
		emitted:    make(chan struct{}),
	}
	service, _, publisher := newTestChatService(provider)

	empty := startInput("   ")
	if _, err := service.StartChat(empty); err == nil {
		t.Fatal("StartChat() accepted an empty message")
	}

	input := startInput("第一条")
	requestID, err := service.StartChat(input)
	if err != nil {
		t.Fatalf("StartChat() error = %v", err)
	}
	<-provider.emitted

	if _, err := service.StartChat(startInput("第二条")); !errors.Is(err, ErrChatBusy) {
		t.Fatalf("second StartChat() error = %v, want ErrChatBusy", err)
	}
	_ = service.CancelChat(requestID)
	waitForTerminal(t, publisher)
}

func TestChatServiceClearConversationPublishesEvent(t *testing.T) {
	provider := &scriptedProvider{chunks: []string{"好"}}
	service, _, publisher := newTestChatService(provider)
	if _, err := service.StartChat(startInput("你好")); err != nil {
		t.Fatalf("StartChat() error = %v", err)
	}
	waitForTerminal(t, publisher)

	if err := service.ClearConversation(context.Background()); err != nil {
		t.Fatalf("ClearConversation() error = %v", err)
	}
	messages, err := service.GetSnapshot(context.Background())
	if err != nil {
		t.Fatalf("GetSnapshot() error = %v", err)
	}
	if len(messages) != 0 {
		t.Fatalf("message count after clear = %d", len(messages))
	}
	_, _, cleared := publisher.snapshot()
	if !cleared {
		t.Fatal("conversation cleared event was not published")
	}
}

func TestChatServiceSendsRecentHistoryToProvider(t *testing.T) {
	provider := &scriptedProvider{chunks: []string{"回答"}}
	service, _, publisher := newTestChatService(provider)

	if _, err := service.StartChat(startInput("第一问")); err != nil {
		t.Fatalf("first StartChat() error = %v", err)
	}
	waitForTerminal(t, publisher)

	if _, err := service.StartChat(startInput("第二问")); err != nil {
		t.Fatalf("second StartChat() error = %v", err)
	}
	waitForTerminal(t, publisher)

	if len(provider.seenMessages) != 3 {
		t.Fatalf("provider context length = %d, want 3", len(provider.seenMessages))
	}
	if provider.seenMessages[0].Content != "第一问" ||
		provider.seenMessages[1].Content != "回答" ||
		provider.seenMessages[2].Content != "第二问" {
		t.Fatalf("provider context = %+v", provider.seenMessages)
	}
}
