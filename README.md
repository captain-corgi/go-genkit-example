# Go Genkit Example with Claude Integration

A demonstration project showcasing Firebase Genkit integration with Anthropic Claude models through an OpenAI-compatible proxy (AgentRouter). This project includes both a simple text generation example and an interactive streaming chat application.

## Features

- ✅ Claude model integration via OpenAI-compatible API
- ✅ Simple text generation flow
- ✅ Interactive streaming chat with real-time responses
- ✅ Genkit Developer UI support
- ✅ Comprehensive Makefile for easy project management
- ✅ Well-documented code patterns

## Prerequisites

- Go 1.25.1 or higher
- Anthropic API key (or compatible proxy key)
- [Genkit CLI](https://firebase.google.com/docs/genkit/get-started) (optional, for Developer UI)

## Quick Start

### 1. Clone and Initialize

```bash
# Initialize project dependencies
make init

# Or manually:
# Install Genkit CLI
curl -sL cli.genkit.dev | bash

# Download dependencies
go mod tidy
```

### 2. Set up API Key

```bash
export ANTHROPIC_API_KEY="your_api_key_here"
```

### 3. Run Applications

**Simple generation:**

```bash
make run
```

**Interactive chat:**

```bash
make run-chat
```

**With Genkit Developer UI:**

```bash
make genkit-ui          # For main application
make genkit-chat-ui     # For chat application
```

## Project Structure

```
.
├── main.go                 # Simple text generation example
├── cmd/
│   └── chat/
│       └── main.go        # Interactive streaming chat
├── CLAUDE.md              # Claude Code instructions
├── GENKIT.md              # Genkit API rules and examples
├── Makefile               # Build and run automation
├── go.mod                 # Go module dependencies
└── .mcp.json             # Genkit MCP server configuration
```

## Makefile Commands

### Build Commands

```bash
make build              # Build main application
make build-chat         # Build chat application
make build-all          # Build all applications
```

### Run Commands

```bash
make run                # Run main application
make run-chat           # Run chat application
make genkit-ui          # Start main app with Developer UI
make genkit-chat-ui     # Start chat app with Developer UI
```

### Development Commands

```bash
make dev                # Quick dev cycle (fmt + build-all)
make check              # Run all checks (fmt + vet + test)
make commit             # Pre-commit validation
make deps               # Update dependencies
```

### Testing Commands

```bash
make test               # Run tests
make test-coverage      # Run tests with coverage report
```

### Code Quality Commands

```bash
make fmt                # Format code
make vet                # Run go vet
make lint               # Run golangci-lint
```

### Utility Commands

```bash
make clean              # Remove build artifacts
make version            # Display versions
make help               # Show all available commands
```

## Architecture

### Proxy Pattern

This application uses a **proxy architecture** to access Claude models through an OpenAI-compatible interface:

```
Application → Genkit SDK → OpenAI Compat Plugin → AgentRouter Proxy → Anthropic API
```

### Configuration

The project uses environment-based configuration:

- `ANTHROPIC_API_KEY`: API key for authentication (required)
- `ANTHROPIC_BASE_URL`: Proxy endpoint (default: `https://agentrouter.org/v1`)
- `ANTHROPIC_MODEL`: Model identifier (default: `openai/claude-sonnet-4-5-20250929`)

## Applications

### 1. Main Application (`main.go`)

A simple demonstration of Genkit flow definition with text generation.

**Features:**

- Flow-based pattern for Developer UI inspection
- API key validation
- Blocking mechanism for persistent running
- Comprehensive error handling

**Usage:**

```bash
# Run directly
make run

# With Developer UI
make genkit-ui

# Build binary
make build
./bin/genkit-example
```

### 2. Chat Application (`cmd/chat/main.go`)

An interactive CLI chat application with real-time streaming responses.

**Features:**

- Streaming text generation
- Conversation history tracking
- Interactive REPL interface
- Graceful error handling

**Usage:**

```bash
# Run directly
make run-chat

# With Developer UI
make genkit-chat-ui

# Build binary
make build-chat
./bin/genkit-chat
```

**Example session:**

```
🤖 Streaming Chat with Claude
Type your messages (or 'exit' to quit)
------------------------------------------

You: What is Genkit?
