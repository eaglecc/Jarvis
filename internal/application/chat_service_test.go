package application

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"jarvis/internal/domain"
	"jarvis/internal/ports"
)

type scriptedProvider struct {
	chunks     []string
	blockAfter bool
	emitted    chan struct{}
}

func (p *scriptedProvider) StreamReply(
	ctx context.Context,
	_ string,
	emit func(delta string) error,
) error {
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
	mu         sync.Mutex
	chats      []domain.ChatEvent
	petStates  []domain.PetState
	terminalCh chan domain.ChatEvent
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

func (p *recordingPublisher) snapshot() ([]domain.ChatEvent, []domain.PetState) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]domain.ChatEvent(nil), p.chats...), append([]domain.PetState(nil), p.petStates...)
}

func TestChatServiceStreamsAndCompletes(t *testing.T) {
	publisher := newRecordingPublisher()
	provider := &scriptedProvider{chunks: []string{"你", "好"}}
	service := NewChatService(&fixedProviderResolver{provider: provider}, publisher)

	requestID, err := service.StartChat("你好")
	if err != nil {
		t.Fatalf("StartChat() error = %v", err)
	}
	if requestID == "" {
		t.Fatal("StartChat() returned an empty request ID")
	}

	select {
	case terminal := <-publisher.terminalCh:
		if terminal.Type != domain.ChatCompleted {
			t.Fatalf("terminal event = %q, want completed", terminal.Type)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for completion")
	}

	chats, petStates := publisher.snapshot()
	if len(chats) != 4 {
		t.Fatalf("chat event count = %d, want 4", len(chats))
	}
	if chats[1].Delta != "你" || chats[2].Delta != "好" {
		t.Fatalf("streamed deltas = %q, %q", chats[1].Delta, chats[2].Delta)
	}
	wantStates := []domain.PetState{domain.PetThinking, domain.PetSpeaking, domain.PetIdle}
	if len(petStates) != len(wantStates) {
		t.Fatalf("pet state count = %d, want %d", len(petStates), len(wantStates))
	}
	for index, want := range wantStates {
		if petStates[index] != want {
			t.Fatalf("petStates[%d] = %q, want %q", index, petStates[index], want)
		}
	}
}

func TestChatServiceCancelsActiveRequest(t *testing.T) {
	publisher := newRecordingPublisher()
	provider := &scriptedProvider{
		chunks:     []string{"部分"},
		blockAfter: true,
		emitted:    make(chan struct{}),
	}
	service := NewChatService(&fixedProviderResolver{provider: provider}, publisher)

	requestID, err := service.StartChat("慢慢回答")
	if err != nil {
		t.Fatalf("StartChat() error = %v", err)
	}

	select {
	case <-provider.emitted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for first chunk")
	}

	if err := service.CancelChat(requestID); err != nil {
		t.Fatalf("CancelChat() error = %v", err)
	}

	select {
	case terminal := <-publisher.terminalCh:
		if terminal.Type != domain.ChatCancelled {
			t.Fatalf("terminal event = %q, want cancelled", terminal.Type)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for cancellation")
	}
}

func TestChatServiceRejectsEmptyAndBusyMessages(t *testing.T) {
	publisher := newRecordingPublisher()
	provider := &scriptedProvider{
		chunks:     []string{"等待"},
		blockAfter: true,
		emitted:    make(chan struct{}),
	}
	service := NewChatService(&fixedProviderResolver{provider: provider}, publisher)

	if _, err := service.StartChat("   "); err == nil {
		t.Fatal("StartChat() accepted an empty message")
	}

	requestID, err := service.StartChat("第一条")
	if err != nil {
		t.Fatalf("StartChat() error = %v", err)
	}
	<-provider.emitted

	if _, err := service.StartChat("第二条"); !errors.Is(err, ErrChatBusy) {
		t.Fatalf("second StartChat() error = %v, want ErrChatBusy", err)
	}
	_ = service.CancelChat(requestID)
	select {
	case <-publisher.terminalCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for cleanup")
	}
}
