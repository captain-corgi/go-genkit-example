# Go Genkit Example with Claude Integration

A demonstration project showcasing Firebase Genkit integration with Anthropic Claude models through an OpenAI-compatible proxy (AgentRouter). This project includes both a simple text generation example and an interactive streaming chat application.

## Features

- ✅ Claude model integration via OpenAI-compatible API
- ✅ Simple text generation flow
- ✅ **Beautiful TUI chat interface powered by Bubble Tea**
- ✅ **Multi-line input with `\` + Ctrl+Enter support**
- ✅ **Slash commands with tab autocomplete** (/help, /quit, /clear, /model)
- ✅ Interactive streaming chat with real-time responses
- ✅ Claude Code-inspired design with modern styling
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

A beautiful TUI (Text User Interface) chat application powered by Bubble Tea with Claude Code-inspired design.

**Features:**

- 🎨 **Modern, Beautiful Interface**
  - Claude Code-inspired color scheme (purple/blue gradients)
  - Styled message bubbles with timestamps
  - Smooth scrolling viewport
  - Professional typography with Lipgloss styling

- ⚡ **Interactive Experience**
  - Real-time streaming responses with visual feedback
  - Loading spinner during generation
  - Responsive layout that adapts to terminal size
  - Enhanced textarea input with cursor
  - **Multi-line input support**: Use `\` + Ctrl+Enter for new lines

- 💬 **Slash Commands with Autocomplete**
  - `/quit` or `/exit` - Exit the application
  - `/clear` - Clear conversation history
  - `/help` - Show all available commands
  - `/model` - Display current model information
  - **Tab autocomplete**: Type `/q` + Tab → `/quit`
  - Command suggestions display while typing

- 🎹 **Keyboard Shortcuts**
  - `Enter` - Send message
  - `Ctrl+Enter` - New line
  - `\` + `Ctrl+Enter` - New line (removes backslash)
  - `Tab` - Autocomplete slash commands
  - `Ctrl+L` - Clear conversation
  - `Ctrl+C` / `Esc` - Quit

- 📊 **Status Bar**
  - Model information
  - Message count
  - Helpful keyboard shortcuts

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

**What you'll see:**

```
✨ Claude Chat - Powered by Genkit

Welcome to Claude Chat!
Start typing your message below and press Enter to send.

Multi-line Input:
  Type \ then press Ctrl+Enter to create a new line
  Or just press Ctrl+Enter for multi-line without \

Slash Commands:
  Type / and press Tab for autocomplete
  /help   - Show all available commands
  /quit   - Exit the application
  /clear  - Clear conversation history

Keyboard shortcuts:
  • Enter - Send message
  • Ctrl+Enter - New line
  • \+Ctrl+Enter - New line (removes \)
  • Tab - Autocomplete commands
  • Ctrl+L - Clear conversation
  • Ctrl+C - Quit

Powered by Firebase Genkit with Claude Sonnet 4.5

┌─────────────────────────────────────────────────────────┐
│ Type your message (\+Ctrl+Enter for new line) or      │
│ /help...                                                │
└─────────────────────────────────────────────────────────┘

Model: Claude Sonnet 4.5  Messages: 0  Help: /help • \+Ctrl+Enter=Newline • Ctrl+C=Quit
```

**Slash Command Examples:**

```bash
# Type /help to see all commands
> /help

# Tab autocomplete - type /q and press Tab
> /q[Tab] → /quit

# Multiple matches - type / and press Tab to see suggestions
> /[Tab]
Suggestions: /quit /exit /clear /help /model

# Clear conversation
> /clear
✓ Conversation cleared

# Show model info
> /model
Current Model: openai/claude-sonnet-4-5-20250929
Base URL: https://agentrouter.org/v1
Messages: 10
```

**Multi-line Input Examples:**

```bash
# Option 1: Using backslash continuation
> Write a poem\[Ctrl+Enter]
  about the ocean\[Ctrl+Enter]
  with vivid imagery[Enter]

# Option 2: Direct Ctrl+Enter (no backslash needed)
> Write a poem[Ctrl+Enter]
  about the ocean[Ctrl+Enter]
  with vivid imagery[Enter]

# Backslash is automatically removed when used
> Hello\[Ctrl+Enter]
  World
# Result: Message sent as "Hello\nWorld" (backslash removed)

# Mix multi-line with slash commands
> /help[Enter]  # Single line command
> Tell me about\[Ctrl+Enter]
  Genkit features[Enter]  # Multi-line message
```

## Dependencies

### Core Dependencies

- **Firebase Genkit** (`github.com/firebase/genkit/go`) - AI framework for building production-ready applications
- **OpenAI Go SDK** (`github.com/openai/openai-go`) - OpenAI-compatible API client

### UI/TUI Dependencies

- **Bubble Tea** (`github.com/charmbracelet/bubbletea`) - TUI framework for building terminal applications
- **Lipgloss** (`github.com/charmbracelet/lipgloss`) - Style definitions for terminal output
- **Bubbles** (`github.com/charmbracelet/bubbles`) - TUI components (textarea, viewport, spinner)

### Installation

All dependencies are automatically managed through Go modules:

```bash
go mod tidy
```

Or use the Makefile:

```bash
make deps
```

## Technical Details

### Bubble Tea Architecture

The chat application follows the Elm Architecture pattern:

1. **Model** - Application state (messages, viewport, textarea, streaming state)
2. **Update** - Handle messages and update state
3. **View** - Render the UI based on current state

### Streaming Integration

The app integrates Genkit's streaming API with Bubble Tea's message-passing system:

```go
// Stream chunks are sent as messages to the Bubble Tea program
genkit.Generate(ctx, g,
    ai.WithPrompt(userInput),
    ai.WithStreaming(func(ctx context.Context, chunk *ai.ModelResponseChunk) error {
        // Send chunk as Bubble Tea message
        chunks <- part.Text
        return nil
    }),
)
```

### Slash Command System

The app implements a flexible slash command system with tab autocomplete:

**Command Structure:**
```go
type SlashCommand struct {
    Name        string                    // Command name (e.g., "/quit")
    Description string                    // User-facing description
    Handler     func(*model) tea.Cmd     // Command execution logic
}
```

**Autocomplete Logic:**
- Detects `/` prefix in input
- Filters matching commands on Tab press
- Single match: auto-completes command
- Multiple matches: displays suggestion box
- Updates suggestions dynamically as user types

**Key Features:**
- Extensible command system - easy to add new commands
- Context-aware handlers with full access to app state
- Visual feedback for command execution
- Unknown command detection with helpful error messages

### Color Scheme

Claude Code-inspired color palette:

- **Primary (Purple)**: `#8B5CF6` - User messages, title, borders
- **Secondary (Blue)**: `#3B82F6` - Assistant messages
- **Accent (Green)**: `#10B981` - Status indicators, spinner
- **Text**: `#E5E7EB` - Main text
- **Dim**: `#9CA3AF` - Timestamps, secondary text
