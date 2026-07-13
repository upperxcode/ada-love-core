package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Initialize database connection
	storage, err := NewSQLiteStorage("./data/ada_storage.db")
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}
	defer storage.Close()

	// Initialize components
	compactor := NewMockCompactor()
	executor := NewMockExecutor()
	llmClient := NewMockLLMClient() // Stub for development

	// Build orchestrator with dependency injection
	orch := NewOrchestrator(storage, llmClient, compactor, executor)

	// Create handlers and router
	handlers := NewHandlers(orch)
	router := NewRouter(handlers)

	// Create HTTP server
	server := &http.Server{
		Addr:         ":8888",
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown handling
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigChan
		log.Printf("Received signal: %v, shutting down gracefully...", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	log.Println("Starting ada-love-core server on :8888")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}

// SQLiteStorage implements StorageEngine
type SQLiteStorage struct {
	db *sql.DB
}

func NewSQLiteStorage(path string) (*SQLiteStorage, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Initialize schema
	schema := `
	CREATE TABLE IF NOT EXISTS greetings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		patterns TEXT NOT NULL,
		response TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		role TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_messages_session ON messages(session_id);
	`

	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	// Insert default greetings if not exists
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM greetings").Scan(&count); err != nil {
		return nil, fmt.Errorf("failed to check greetings: %w", err)
	}

	if count == 0 {
		_, _ = db.Exec(`
				INSERT INTO greetings (patterns, response) VALUES
				('hello,hi,hey,olá,oi', 'Hello! How can I help you today?'),
				('bom dia,boa tarde,boa noite', 'Olá! Como posso ajudar você hoje?')
			`)
	}

	return &SQLiteStorage{db: db}, nil
}

func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}

func (s *SQLiteStorage) GetGreetings() ([]Greeting, error) {
	rows, err := s.db.Query("SELECT patterns, response FROM greetings")
	if err != nil {
		return nil, fmt.Errorf("failed to query greetings: %w", err)
	}
	defer rows.Close()

	var greetings []Greeting
	for rows.Next() {
		var g Greeting
		if err := rows.Scan(&g.Patterns, &g.Response); err != nil {
			return nil, fmt.Errorf("failed to scan greeting: %w", err)
		}
		greetings = append(greetings, g)
	}
	return greetings, nil
}

func (s *SQLiteStorage) GetMessagesBySession(sessionID string) ([]Message, error) {
	rows, err := s.db.Query(
		"SELECT id, session_id, role, content, created_at FROM messages WHERE session_id = ? ORDER BY created_at ASC",
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query messages: %w", err)
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.SessionID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}
		messages = append(messages, m)
	}
	return messages, nil
}

func (s *SQLiteStorage) SaveMessage(msg Message) error {
	_, err := s.db.Exec(
		"INSERT INTO messages (id, session_id, role, content, created_at) VALUES (?, ?, ?, ?, ?)",
		msg.ID, msg.SessionID, msg.Role, msg.Content, msg.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to save message: %w", err)
	}
	return nil
}

// MockLLMClient for development
type MockLLMClient struct{}

func NewMockLLMClient() *MockLLMClient {
	return &MockLLMClient{}
}

func (m *MockLLMClient) Generate(ctx context.Context, prompt string) (<-chan LLMToken, error) {
	ch := make(chan LLMToken, 10)
	go func() {
		defer close(ch)
		// Mock streaming response
		response := "This is a mock response. The real LLM client will be injected later."
		for _, r := range response {
			select {
			case <-ctx.Done():
				return
			case ch <- LLMToken{Token: string(r), Done: false}:
			case <-time.After(10 * time.Millisecond):
			}
		}
		ch <- LLMToken{Done: true}
	}()
	return ch, nil
}
