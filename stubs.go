package main

import (
	"context"
	"fmt"
)

// MockCompactor is a stub implementation for testing
type MockCompactor struct{}

func NewMockCompactor() *MockCompactor {
	return &MockCompactor{}
}

func (m *MockCompactor) Compact(_ context.Context, systemPrompt string, history []string, limit int) (string, error) {
	// Simple mock: concatenate history up to limit
	if len(history) == 0 {
		return systemPrompt, nil
	}
	result := systemPrompt
	for _, msg := range history {
		if len(result)+len(msg) > limit {
			break
		}
		result += "\n" + msg
	}
	return result, nil
}

// MockExecutor is a stub implementation for testing
type MockExecutor struct{}

func NewMockExecutor() *MockExecutor {
	return &MockExecutor{}
}

func (m *MockExecutor) ExecuteCommand(_ context.Context, cmd string, args []string) (string, error) {
	return fmt.Sprintf("[MOCK] Would execute: %s %v", cmd, args), nil
}
