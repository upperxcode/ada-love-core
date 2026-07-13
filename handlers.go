package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// ChatRequest represents the incoming chat request
type ChatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
}

// ChatResponse represents the chat response
type ChatResponse struct {
	Response string `json:"response"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Handlers contains HTTP handlers
type Handlers struct {
	Orchestrator *Orchestrator
}

// NewHandlers creates new HTTP handlers
func NewHandlers(orch *Orchestrator) *Handlers {
	return &Handlers{Orchestrator: orch}
}

// HandleChat handles POST /api/chat
func (h *Handlers) HandleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.SessionID == "" {
		h.writeJSONError(w, http.StatusBadRequest, "session_id is required")
		return
	}

	if strings.TrimSpace(req.Message) == "" {
		h.writeJSONError(w, http.StatusBadRequest, "message is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	response, err := h.Orchestrator.ProcessMessage(ctx, req.SessionID, req.Message)
	if err != nil {
		h.writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, ChatResponse{Response: response})
}

// HandleChatStream handles GET /api/chat/stream (SSE)
func (h *Handlers) HandleChatStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		h.writeJSONError(w, http.StatusBadRequest, "session_id is required")
		return
	}

	message := r.URL.Query().Get("message")
	if message == "" {
		h.writeJSONError(w, http.StatusBadRequest, "message is required")
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		h.writeJSONError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()

	tokens, err := h.Orchestrator.ProcessMessageStream(ctx, sessionID, message)
	if err != nil {
		h.writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case token, ok := <-tokens:
			if !ok {
				return
			}
			if token.Done {
				return
			}
			// SSE format: data: <payload>\n\n
			_, _ = w.Write([]byte("data: " + token.Token + "\n\n"))
			flusher.Flush()
		}
	}
}

// HandleListWorkspaces handles GET /api/workspaces
func (h *Handlers) HandleListWorkspaces(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	workspaces, err := h.Orchestrator.ListWorkspaces()
	if err != nil {
		h.writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, workspaces)
}

// HandleCreateWorkspace handles POST /api/workspaces
func (h *Handlers) HandleCreateWorkspace(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	workspace, err := h.Orchestrator.CreateWorkspace(req.Name)
	if err != nil {
		h.writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusCreated, workspace)
}

func (h *Handlers) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *Handlers) writeJSONError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, ErrorResponse{
		Error:   http.StatusText(status),
		Message: message,
	})
}
