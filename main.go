package main

import (
	"context"
	"fmt"
	"log"
	"os"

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

	// Define a flow for menu item generation
	genkit.DefineFlow(g, "pirateMenuFlow",
		func(ctx context.Context, topic string) (string, error) {
			if topic == "" {
				topic = "pirate themed restaurant"
			}

			resp, err := genkit.Generate(ctx, g,
				ai.WithPrompt(fmt.Sprintf("Invent a creative menu item for a %s.", topic)),
			)
			if err != nil {
				return "", fmt.Errorf("failed to generate menu item: %w", err)
			}

			return resp.Text(), nil
		},
	)

	log.Println("Genkit initialized successfully")
	log.Printf("Run 'genkit start -- go run main.go' to inspect flows in the Developer UI")
	log.Println("Flows defined: pirateMenuFlow")

	// Keep the main function running for Genkit Developer UI inspection
	<-ctx.Done()
}
