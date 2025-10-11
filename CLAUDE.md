# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go application demonstrating Firebase Genkit integration using Anthropic Claude models through an OpenAI-compatible proxy (AgentRouter). The project showcases how to use Genkit's compatibility layer to access Claude models via the OpenAI plugin interface.

## Development Commands

### Build and Run
```bash
# Run the application directly
go run main.go

# Build executable
go build -o bin/genkit-example

# Run with Genkit Developer UI (for flow inspection)
genkit start -- go run main.go
```

### Dependencies
```bash
# Install/update dependencies
go get github.com/firebase/genkit/go/genkit
go get github.com/firebase/genkit/go/plugins/compat_oai/openai
go get github.com/firebase/genkit/go/ai
go get github.com/openai/openai-go

# Tidy dependencies
go mod tidy
```

### Genkit CLI
```bash
# Install Genkit CLI (if not already installed)
curl -sL cli.genkit.dev | bash

# Start Genkit Dev UI for flow inspection
genkit start -- go run main.go
```

## Architecture

### Proxy Pattern
The application uses a **proxy architecture** to access Claude models through an OpenAI-compatible interface:

```
Application → Genkit SDK → OpenAI Compat Plugin → AgentRouter Proxy → Anthropic API
```

This approach allows using Claude models without a native Anthropic Genkit plugin by leveraging the `compat_oai/openai` compatibility layer.

### Configuration Pattern
Environment-based configuration with hardcoded defaults:
- `ANTHROPIC_API_KEY`: Required environment variable for authentication
- `ANTHROPIC_BASE_URL`: Proxy endpoint (currently `https://agentrouter.org`)
- `ANTHROPIC_MODEL`: Model identifier in OpenAI-compatible format (`openai/claude-sonnet-4-5-20250929`)

### Key Architectural Decisions

1. **OpenAI Compatibility Layer**: Uses `github.com/firebase/genkit/go/plugins/compat_oai/openai` instead of a native Anthropic plugin
2. **Custom Base URL**: Configures `option.WithBaseURL()` to point to AgentRouter proxy
3. **Model Naming Convention**: Uses `openai/` prefix for Claude models to work with the compatibility layer
4. **Single-File Application**: All logic in `main.go` for simplicity (typical for Genkit examples)

## Important Constraints

### Genkit Command Execution
**DO NOT run Genkit commands** (`genkit start`, `genkit flow:run`) directly via Bash tool as they are blocking and will hang the session. Instead:
- Provide the full command for the user to run in their terminal
- Example: "Run `genkit start -- go run main.go` in your terminal to start the Developer UI"

### Model Provider Configuration
When modifying or extending the code:
- The current setup uses Claude via AgentRouter proxy
- To switch providers, update both the plugin initialization and model name
- Refer to `GENKIT.md` for supported model configurations across different plugins
- Custom base URLs require `option.WithBaseURL()` and `option.WithAPIKey()` options

### Flow Inspection Requirements
For flows to be inspectable in Genkit Developer UI:
- Main function must remain running (use `<-ctx.Done()` or similar blocking mechanism)
- Current implementation exits immediately after generation; add blocking for UI inspection

## Code Organization Patterns

### Standard Genkit Go Structure
```go
// 1. Initialize context
ctx := context.Background()

// 2. Configure provider options (if using custom endpoints)
opts := []option.RequestOption{
    option.WithAPIKey(API_KEY),
    option.WithBaseURL(BASE_URL),
}

// 3. Initialize Genkit with plugin
g := genkit.Init(ctx,
    genkit.WithPlugins(&openai.OpenAI{Opts: opts}),
    genkit.WithDefaultModel(MODEL_NAME),
)

// 4. Use genkit.Generate() or genkit.DefineFlow()
// 5. Keep main running for UI inspection: <-ctx.Done()
```

### Adding New Flows
When creating new Genkit flows, use `genkit.DefineFlow()` pattern from GENKIT.md:
```go
genkit.DefineFlow(g, "flowName",
    func(ctx context.Context, input InputType) (OutputType, error) {
        // Flow logic
    },
)
```

## Reference Documentation

The `GENKIT.md` file contains comprehensive examples and patterns for:
- Basic inference (text generation)
- Text-to-speech generation
- Image generation
- Recommended models per task type
- Running and inspecting flows

Always consult GENKIT.md when implementing new Genkit features or flows.

<genkit_prompts hash="7fb2e1d5">
<!-- Genkit Context - Auto-generated, do not edit -->

Genkit Framework Instructions:
 - @./GENKIT.md

</genkit_prompts>