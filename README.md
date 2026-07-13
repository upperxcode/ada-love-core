# ada-love-core

The central orchestrator service for the Agent OS. Ties together storage, LLM client, and routes HTTP traffic.

## Architecture

```
ada-love-core/
├── go.mod
├── main.go             # Application bootstrap (dependency injection and server run)
├── router.go           # HTTP routing (endpoints, CORS, standard library net/http)
├── orchestrator.go     # The message processing pipeline (The Brain)
├── handlers.go         # HTTP handlers (JSON endpoints and SSE streaming)
├── interfaces.go       # Abstract contracts for missing modules (Executor, Compactor)
├── stubs.go            # Temporary/mock implementations of interfaces for testing
└── data/               # SQLite database storage
```

## Features

- **Static Routing**: Fast-path responses for greetings (0ms, 0 tokens)
- **History Lookup**: Session-based chat history
- **Context Compaction**: Token budget management
- **LLM Generation**: Streaming responses via SSE
- **Persistence**: SQLite storage with proper indexing

## API Endpoints

### GET /api/workspaces
Lists all active workspaces.

**Response:**
```json
[
  {"id": "default", "name": "Default Workspace", "created_at": "2024-01-01T00:00:00Z"}
]
```

### POST /api/chat
Sends a chat message to the assistant.

**Request:**
```json
{
  "session_id": "uuid-string",
  "message": "Hello!"
}
```

**Response:**
```json
{
  "response": "Hello! How can I help you today?"
}
```

### GET /api/chat/stream?session_id=...&message=...
Server-Sent Events stream for real-time token streaming.

**Response (SSE format):**
```
data: H
data: e
data: l
data: l
data: o
```

### POST /api/workspaces/create
Creates a new workspace.

**Request:**
```json
{
  "name": "My Workspace"
}
```

**Response:**
```json
{
  "id": "uuid-string",
  "name": "My Workspace",
  "created_at": "2024-01-01T00:00:00Z"
}
```

## Running

```bash
go run .
```

Server starts on `http://localhost:8888`

## Dependencies

- `github.com/google/uuid` - UUID generation
- `github.com/mattn/go-sqlite3` - SQLite database driver (CGO required)

## Extending

The `Compactor` and `Executor` interfaces can be implemented and injected at startup in `main.go` to replace the mock implementations with real ones.