package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/compat_oai/openai"
	"github.com/openai/openai-go/option"
)

var (
	ANTHROPIC_API_KEY  = os.Getenv("ANTHROPIC_API_KEY")
	ANTHROPIC_BASE_URL = "https://agentrouter.org/v1"
	ANTHROPIC_MODEL    = "openai/claude-sonnet-4-5-20250929"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func main() {
	ctx := context.Background()

	// Validate API key
	if ANTHROPIC_API_KEY == "" {
		log.Fatal("ANTHROPIC_API_KEY environment variable is required")
	}

	// Custom base URL for OpenAI-compatible services
	opts := []option.RequestOption{
		option.WithAPIKey(ANTHROPIC_API_KEY),
		option.WithBaseURL(ANTHROPIC_BASE_URL),
	}

	g := genkit.Init(ctx,
		genkit.WithPlugins(&openai.OpenAI{Opts: opts}),
		genkit.WithDefaultModel(ANTHROPIC_MODEL),
	)

	// Define streaming chat flow
	genkit.DefineFlow(g, "streamingChatFlow",
		func(ctx context.Context, input struct {
			Messages []ChatMessage `json:"messages"`
		}) (string, error) {
			if len(input.Messages) == 0 {
				return "", fmt.Errorf("messages cannot be empty")
			}

			// Convert messages to prompt format
			var promptParts []string
			for _, msg := range input.Messages {
				promptParts = append(promptParts, fmt.Sprintf("%s: %s", msg.Role, msg.Content))
			}
			prompt := strings.Join(promptParts, "\n")

			// Generate with streaming
			response, err := genkit.Generate(ctx, g,
				ai.WithPrompt(prompt),
				ai.WithStreaming(func(ctx context.Context, chunk *ai.ModelResponseChunk) error {
					if chunk.Content != nil {
						for _, part := range chunk.Content {
							fmt.Print(part.Text)
						}
					}
					return nil
				}),
			)
			if err != nil {
				return "", fmt.Errorf("failed to generate response: %w", err)
			}

			fmt.Println() // New line after streaming

			return response.Text(), nil
		},
	)

	// Interactive CLI chat
	fmt.Println("🤖 Streaming Chat with Claude")
	fmt.Println("Type your messages (or 'exit' to quit)")
	fmt.Println("------------------------------------------")

	scanner := bufio.NewScanner(os.Stdin)
	var conversationHistory []ChatMessage

	for {
		fmt.Print("\nYou: ")
		if !scanner.Scan() {
			break
		}

		userInput := strings.TrimSpace(scanner.Text())
		if userInput == "" {
			continue
		}

		if strings.ToLower(userInput) == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		// Add user message to history
		conversationHistory = append(conversationHistory, ChatMessage{
			Role:    "user",
			Content: userInput,
		})

		// Generate streaming response
		fmt.Print("\nAssistant: ")

		response, err := genkit.Generate(ctx, g,
			ai.WithPrompt(userInput),
			ai.WithStreaming(func(ctx context.Context, chunk *ai.ModelResponseChunk) error {
				if chunk.Content != nil {
					for _, part := range chunk.Content {
						fmt.Print(part.Text)
					}
				}
				return nil
			}),
		)
		if err != nil {
			log.Printf("Error: %v", err)
			continue
		}

		fmt.Println() // New line after streaming

		// Add assistant response to history
		conversationHistory = append(conversationHistory, ChatMessage{
			Role:    "assistant",
			Content: response.Text(),
		})
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading input: %v", err)
	}
}
