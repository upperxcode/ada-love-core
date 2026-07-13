package main

import (
	"context"
	"testing"
)

// MockStorage implements StorageEngine for testing
type MockStorage struct {
	greetings []Greeting
	messages  []Message
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		greetings: []Greeting{
			{Patterns: []string{"hello"}, Response: "Hello! How can I help?"},
		},
		messages: []Message{},
	}
}

func (m *MockStorage) GetGreetings() ([]Greeting, error) {
	return m.greetings, nil
}

func (m *MockStorage) GetMessagesBySession(sessionID string) ([]Message, error) {
	var filtered []Message
	for _, msg := range m.messages {
		if msg.SessionID == sessionID {
			filtered = append(filtered, msg)
		}
	}
	return filtered, nil
}

func (m *MockStorage) SaveMessage(msg Message) error {
	m.messages = append(m.messages, msg)
	return nil
}

func TestStaticRouting(t *testing.T) {
	storage := NewMockStorage()
	compactor := NewMockCompactor()
	executor := NewMockExecutor()
	llm := NewMockLLMClient()

	orch := NewOrchestrator(storage, llm, compactor, executor)

	// Test greeting match
	resp, err := orch.ProcessMessage(context.Background(), "test-session", "hello there")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if resp != "Hello! How can I help?" {
		t.Errorf("Expected greeting response, got: %s", resp)
	}
}

func TestMessagePersistence(t *testing.T) {
	storage := NewMockStorage()
	compactor := NewMockCompactor()
	executor := NewMockExecutor()
	llm := NewMockLLMClient()

	orch := NewOrchestrator(storage, llm, compactor, executor)

	// Use a message that won't match static routes
	_, err := orch.ProcessMessage(context.Background(), "persist-test", "Tell me about Go")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	messages, err := storage.GetMessagesBySession("persist-test")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(messages) != 2 {
		t.Errorf("Expected 2 messages (user + assistant), got: %d", len(messages))
	}
}

func TestMockCompactor(t *testing.T) {
	c := NewMockCompactor()

	// Test empty history
	resp, err := c.Compact(context.Background(), "System prompt", nil, 1000)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if resp != "System prompt" {
		t.Errorf("Expected system prompt, got: %s", resp)
	}
}

func TestMockExecutor(t *testing.T) {
	e := NewMockExecutor()

	resp, err := e.ExecuteCommand(context.Background(), "ls", []string{"-la"})
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if resp == "" {
		t.Error("Expected non-empty response")
	}
}