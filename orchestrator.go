package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Orchestrator is the central message processing pipeline
type Orchestrator struct {
	Storage   StorageEngine
	LLMClient LLMClient
	Compactor Compactor
	Executor  Executor
}

// NewOrchestrator creates a new orchestrator with dependency injection
func NewOrchestrator(storage StorageEngine, llm LLMClient, compactor Compactor, executor Executor) *Orchestrator {
	return &Orchestrator{
		Storage:   storage,
		LLMClient: llm,
		Compactor: compactor,
		Executor:  executor,
	}
}

// ProcessMessage handles the full message processing flow
func (o *Orchestrator) ProcessMessage(ctx context.Context, sessionID, userInput string) (string, error) {
	// 1. Static Routing (Deterministic Fast Pass)
	if response, matched := o.checkStaticRoutes(userInput); matched {
		return response, nil
	}

	// 2. History Lookup
	history, err := o.Storage.GetMessagesBySession(sessionID)
	if err != nil {
		return "", fmt.Errorf("failed to load session history: %w", err)
	}

	// 3. Build prompt with compaction
	systemPrompt := "You are a helpful AI assistant."
	tokensLimit := 8000
	compactedPrompt, err := o.Compactor.Compact(ctx, systemPrompt, o.formatHistory(history), tokensLimit)
	if err != nil {
		return "", fmt.Errorf("failed to compact context: %w", err)
	}

	// 4. LLM Generation
	fullPrompt := compactedPrompt + "\n\nUser: " + userInput
	assistantResponse, err := o.generateWithLLM(ctx, fullPrompt)
	if err != nil {
		return "", fmt.Errorf("LLM generation failed: %w", err)
	}

	// 5. Persistence
	msg := Message{
		ID:        uuid.New().String(),
		SessionID: sessionID,
		Role:      "user",
		Content:   userInput,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	if err := o.Storage.SaveMessage(msg); err != nil {
		// Log but don't fail - user's message is valid
	}

	assistantMsg := Message{
		ID:        uuid.New().String(),
		SessionID: sessionID,
		Role:      "assistant",
		Content:   assistantResponse,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	if err := o.Storage.SaveMessage(assistantMsg); err != nil {
		// Log but don't fail - response is valid
	}

	return assistantResponse, nil
}

// ProcessMessageStream handles streaming message processing
func (o *Orchestrator) ProcessMessageStream(ctx context.Context, sessionID, userInput string) (<-chan LLMToken, error) {
	// 1. Static Routing (Deterministic Fast Pass)
	if response, matched := o.checkStaticRoutes(userInput); matched {
		ch := make(chan LLMToken, 1)
		go func() {
			defer close(ch)
			ch <- LLMToken{Token: response, Done: true}
		}()
		return ch, nil
	}

	// 2. History Lookup
	history, err := o.Storage.GetMessagesBySession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to load session history: %w", err)
	}

	// 3. Build prompt with compaction
	systemPrompt := "You are a helpful AI assistant."
	tokensLimit := 8000
	compactedPrompt, err := o.Compactor.Compact(ctx, systemPrompt, o.formatHistory(history), tokensLimit)
	if err != nil {
		return nil, fmt.Errorf("failed to compact context: %w", err)
	}

	// 4. LLM Generation with streaming
	fullPrompt := compactedPrompt + "\n\nUser: " + userInput
	return o.LLMClient.Generate(ctx, fullPrompt)
}

func (o *Orchestrator) checkStaticRoutes(userInput string) (string, bool) {
	greetings, err := o.Storage.GetGreetings()
	if err != nil {
		return "", false
	}

	normalized := strings.ToLower(strings.TrimSpace(userInput))
	for _, g := range greetings {
		// Divide os padrões salvos por vírgula no banco
		patterns := strings.Split(g.Patterns, ",")
		for _, pattern := range patterns {
			trimmedPattern := strings.ToLower(strings.TrimSpace(pattern))
			if trimmedPattern != "" && strings.Contains(normalized, trimmedPattern) {
				return g.Response, true
			}
		}
	}
	return "", false
}

func (o *Orchestrator) formatHistory(history []Message) []string {
	var formatted []string
	for _, msg := range history {
		role := "User"
		if msg.Role == "assistant" {
			role = "Assistant"
		}
		formatted = append(formatted, fmt.Sprintf("%s: %s", role, msg.Content))
	}
	return formatted
}

func (o *Orchestrator) generateWithLLM(ctx context.Context, prompt string) (string, error) {
	tokens, err := o.LLMClient.Generate(ctx, prompt)
	if err != nil {
		return "", err
	}

	var response strings.Builder
	// Consome todo o canal até que ele seja fechado pelo remetente, evitando vazamento de goroutines
	for token := range tokens {
		if !token.Done {
			response.WriteString(token.Token)
		}
	}
	return response.String(), nil
}

// ListWorkspaces returns all active workspaces
func (o *Orchestrator) ListWorkspaces() ([]map[string]interface{}, error) {
	// Placeholder - would query storage for workspaces
	return []map[string]interface{}{
		{"id": "default", "name": "Default Workspace", "created_at": time.Now().UTC().Format(time.RFC3339)},
	}, nil
}

// CreateWorkspace creates a new workspace
func (o *Orchestrator) CreateWorkspace(name string) (map[string]interface{}, error) {
	workspaceID := uuid.New().String()
	return map[string]interface{}{
		"id":         workspaceID,
		"name":       name,
		"created_at": time.Now().UTC().Format(time.RFC3339),
	}, nil
}
