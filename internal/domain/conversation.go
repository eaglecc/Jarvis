package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const DefaultConversationID = "default"

type MessageRole string

const (
	MessageRoleSystem    MessageRole = "system"
	MessageRoleUser      MessageRole = "user"
	MessageRoleAssistant MessageRole = "assistant"
)

type MessageStatus string

const (
	MessageStatusStreaming   MessageStatus = "streaming"
	MessageStatusCompleted   MessageStatus = "completed"
	MessageStatusCancelled   MessageStatus = "cancelled"
	MessageStatusFailed      MessageStatus = "failed"
	MessageStatusInterrupted MessageStatus = "interrupted"
)

type Conversation struct {
	ID        string
	Title     string
	CreatedAt string
	UpdatedAt string
}

type WindowPosition struct {
	ScreenID string `json:"screenId"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
}

type Message struct {
	ID                string
	ConversationID    string
	Sequence          int64
	Role              MessageRole
	Content           string
	Status            MessageStatus
	RequestID         string
	ProviderProfileID string
	ErrorCode         string
	CreatedAt         string
	UpdatedAt         string
}

func ValidateMessageID(id string) error {
	id = strings.TrimSpace(id)
	if id == "" || len(id) > 80 {
		return NewError(CodeInvalidConfig, "消息标识无效", false, nil)
	}
	for _, char := range id {
		if (char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '-' ||
			char == '_' {
			continue
		}
		return NewError(CodeInvalidConfig, "消息标识包含非法字符", false, nil)
	}
	return nil
}

func ValidateMessageContent(content string) error {
	if strings.TrimSpace(content) == "" {
		return NewError(CodeInvalidConfig, "消息不能为空", false, nil)
	}
	if utf8.RuneCountInString(content) > 12_000 {
		return NewError(CodeInvalidConfig, "消息过长，请缩短后再发送", false, nil)
	}
	return nil
}

func ValidateTerminalMessageStatus(status MessageStatus) error {
	switch status {
	case MessageStatusCompleted, MessageStatusCancelled, MessageStatusFailed:
		return nil
	default:
		return fmt.Errorf("invalid terminal message status %q", status)
	}
}
