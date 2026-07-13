package main

import (
	"net/http"
	"time"
)

// NewRouter creates and configures the HTTP router with all routes
func NewRouter(h *Handlers) http.Handler {
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/workspaces", h.HandleListWorkspaces)
	mux.HandleFunc("/api/workspaces/create", h.HandleCreateWorkspace)
	mux.HandleFunc("/api/chat", h.HandleChat)
	mux.HandleFunc("/api/chat/stream", h.HandleChatStream)

	// Wrap with middleware
	return loggingMiddleware(corsMiddleware(mux))
}

// CORS middleware
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Logging middleware
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		remoteAddr := r.RemoteAddr
		if remoteAddr == "" {
			remoteAddr = "unknown"
		}
		_ = start // Will be used for duration in production
		_ = remoteAddr
		next.ServeHTTP(w, r)
	})
}
