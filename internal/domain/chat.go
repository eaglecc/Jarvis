package domain

const ChatProtocolVersion = 1

type ChatEventType string

const (
	ChatStarted   ChatEventType = "started"
	ChatDelta     ChatEventType = "delta"
	ChatCompleted ChatEventType = "completed"
	ChatCancelled ChatEventType = "cancelled"
	ChatFailed    ChatEventType = "failed"
)

type AppError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
}

type ChatEvent struct {
	ProtocolVersion int           `json:"protocolVersion"`
	RequestID       string        `json:"requestId"`
	Type            ChatEventType `json:"type"`
	Delta           string        `json:"delta,omitempty"`
	Error           *AppError     `json:"error,omitempty"`
}

type PetState string

const (
	PetIdle      PetState = "idle"
	PetListening PetState = "listening"
	PetThinking  PetState = "thinking"
	PetSpeaking  PetState = "speaking"
	PetSleeping  PetState = "sleeping"
	PetError     PetState = "error"
)

type PetStateEvent struct {
	State PetState `json:"state"`
}
