package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"jarvis/internal/domain"
)

func TestRepositoryPersistsAndFiltersConversationMessages(t *testing.T) {
	repository := openTestRepository(t, filepath.Join(t.TempDir(), "jarvis.db"))
	conversation, err := repository.Initialize(context.Background())
	if err != nil {
		t.Fatalf("Initialize() error = %v", err)
	}

	user, assistant, err := repository.StartTurn(
		context.Background(),
		conversation.ID,
		domain.Message{ID: "user-1", Role: domain.MessageRoleUser, Content: "你好", RequestID: "r1"},
		domain.Message{ID: "assistant-1", Role: domain.MessageRoleAssistant, RequestID: "r1"},
	)
	if err != nil {
		t.Fatalf("StartTurn() error = %v", err)
	}
	if user.Sequence != 1 || assistant.Sequence != 2 {
		t.Fatalf("sequences = %d, %d", user.Sequence, assistant.Sequence)
	}
	if err := repository.SaveAssistantResult(
		context.Background(),
		conversation.ID,
		assistant.ID,
		"你好呀",
		domain.MessageStatusCompleted,
		"",
	); err != nil {
		t.Fatalf("SaveAssistantResult() error = %v", err)
	}

	failedUser, failedAssistant, err := repository.StartTurn(
		context.Background(),
		conversation.ID,
		domain.Message{ID: "user-2", Role: domain.MessageRoleUser, Content: "第二次", RequestID: "r2"},
		domain.Message{ID: "assistant-2", Role: domain.MessageRoleAssistant, RequestID: "r2"},
	)
	if err != nil {
		t.Fatalf("second StartTurn() error = %v", err)
	}
	if failedUser.Sequence != 3 || failedAssistant.Sequence != 4 {
		t.Fatalf("second sequences = %d, %d", failedUser.Sequence, failedAssistant.Sequence)
	}
	if err := repository.SaveAssistantResult(
		context.Background(),
		conversation.ID,
		failedAssistant.ID,
		"",
		domain.MessageStatusFailed,
		string(domain.CodeNetworkUnavailable),
	); err != nil {
		t.Fatalf("save failed assistant error = %v", err)
	}

	all, err := repository.ListMessages(context.Background(), conversation.ID)
	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	if len(all) != 4 {
		t.Fatalf("all message count = %d, want 4", len(all))
	}

	recent, err := repository.RecentContextMessages(context.Background(), conversation.ID, 10)
	if err != nil {
		t.Fatalf("RecentContextMessages() error = %v", err)
	}
	if len(recent) != 3 ||
		recent[0].ID != "user-1" ||
		recent[1].ID != "assistant-1" ||
		recent[2].ID != "user-2" {
		t.Fatalf("recent context = %+v", recent)
	}
}

func TestRepositoryRepairsStreamingMessagesOnInitialize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jarvis.db")
	first, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	conversation, err := first.Initialize(context.Background())
	if err != nil {
		t.Fatalf("Initialize() error = %v", err)
	}
	_, assistant, err := first.StartTurn(
		context.Background(),
		conversation.ID,
		domain.Message{ID: "user-recover", Role: domain.MessageRoleUser, Content: "中断", RequestID: "recover"},
		domain.Message{ID: "assistant-recover", Role: domain.MessageRoleAssistant, RequestID: "recover"},
	)
	if err != nil {
		t.Fatalf("StartTurn() error = %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	second, err := Open(path)
	if err != nil {
		t.Fatalf("reopen error = %v", err)
	}
	t.Cleanup(func() { _ = second.Close() })
	recoveredConversation, err := second.Initialize(context.Background())
	if err != nil {
		t.Fatalf("second Initialize() error = %v", err)
	}
	messages, err := second.ListMessages(context.Background(), recoveredConversation.ID)
	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("message count = %d, want 2", len(messages))
	}
	if messages[1].ID != assistant.ID || messages[1].Status != domain.MessageStatusInterrupted {
		t.Fatalf("recovered assistant = %+v", messages[1])
	}
}

func TestRepositoryClearConversation(t *testing.T) {
	repository := openTestRepository(t, filepath.Join(t.TempDir(), "jarvis.db"))
	conversation, err := repository.Initialize(context.Background())
	if err != nil {
		t.Fatalf("Initialize() error = %v", err)
	}
	_, assistant, err := repository.StartTurn(
		context.Background(),
		conversation.ID,
		domain.Message{ID: "user-clear", Role: domain.MessageRoleUser, Content: "清空", RequestID: "clear"},
		domain.Message{ID: "assistant-clear", Role: domain.MessageRoleAssistant, RequestID: "clear"},
	)
	if err != nil {
		t.Fatalf("StartTurn() error = %v", err)
	}
	if err := repository.SaveAssistantResult(
		context.Background(),
		conversation.ID,
		assistant.ID,
		"完成",
		domain.MessageStatusCompleted,
		"",
	); err != nil {
		t.Fatalf("SaveAssistantResult() error = %v", err)
	}

	if err := repository.ClearConversation(context.Background(), conversation.ID); err != nil {
		t.Fatalf("ClearConversation() error = %v", err)
	}
	messages, err := repository.ListMessages(context.Background(), conversation.ID)
	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	if len(messages) != 0 {
		t.Fatalf("message count after clear = %d", len(messages))
	}
}

func TestRepositoryPersistsPetWindowPosition(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jarvis.db")
	first := openTestRepository(t, path)

	position := domain.WindowPosition{
		ScreenID: "display-1",
		X:        120,
		Y:        340,
	}
	if err := first.SaveWindowPosition(context.Background(), position); err != nil {
		t.Fatalf("SaveWindowPosition() error = %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	second, err := Open(path)
	if err != nil {
		t.Fatalf("reopen error = %v", err)
	}
	t.Cleanup(func() { _ = second.Close() })
	loaded, found, err := second.LoadWindowPosition(context.Background())
	if err != nil {
		t.Fatalf("LoadWindowPosition() error = %v", err)
	}
	if !found || loaded != position {
		t.Fatalf("loaded position = %+v found=%v", loaded, found)
	}
}

func openTestRepository(t *testing.T, path string) *Repository {
	t.Helper()
	repository, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = repository.Close() })
	return repository
}
