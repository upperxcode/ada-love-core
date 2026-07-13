package main

import "context"

// Compactor reduces context window pressure by summarizing history
type Compactor interface {
	Compact(ctx context.Context, systemPrompt string, history []string, limit int) (string, error)
}

// Executor runs terminal tools or file patches
type Executor interface {
	ExecuteCommand(ctx context.Context, cmd string, args []string) (string, error)
}

// StorageEngine defines the storage interface (from ada-storage-module)
type StorageEngine interface {
	GetGreetings() ([]Greeting, error)
	GetMessagesBySession(sessionID string) ([]Message, error)
	SaveMessage(msg Message) error
}

// LLMClient defines the LLM interface (from ada-llm-client)
type LLMClient interface {
	Generate(ctx context.Context, prompt string) (<-chan LLMToken, error)
}

// Greeting represents a static greeting response
type Greeting struct {
	Patterns string `json:"patterns"` // CSV format for SQLite compatibility
	Response string `json:"response"`
}

// Message represents a chat message
type Message struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	Role      string `json:"role"` // "user" or "assistant"
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

// LLMToken represents a streaming token from the LLM
type LLMToken struct {
	Token        string `json:"token"`
	Done         bool   `json:"done"`
	FinishReason string `json:"finish_reason,omitempty"`
}
