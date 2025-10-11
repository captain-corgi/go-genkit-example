package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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

// Styles
var (
	// Color palette inspired by Claude Code
	primaryColor   = lipgloss.Color("#8B5CF6") // Purple
	secondaryColor = lipgloss.Color("#3B82F6") // Blue
	accentColor    = lipgloss.Color("#10B981") // Green
	textColor      = lipgloss.Color("#E5E7EB") // Light gray
	dimColor       = lipgloss.Color("#9CA3AF") // Dim gray
	bgColor        = lipgloss.Color("#1F2937") // Dark gray
	errorColor     = lipgloss.Color("#EF4444") // Red
	warningColor   = lipgloss.Color("#F59E0B") // Orange

	// Message styles
	userMessageStyle = lipgloss.NewStyle().
				Foreground(textColor).
				Background(primaryColor).
				Padding(0, 1).
				MarginTop(1).
				MarginLeft(2).
				Bold(true)

	assistantMessageStyle = lipgloss.NewStyle().
				Foreground(textColor).
				Background(secondaryColor).
				Padding(0, 1).
				MarginTop(1).
				MarginLeft(2).
				Bold(true)

	messageContentStyle = lipgloss.NewStyle().
				Foreground(textColor).
				MarginLeft(4).
				MarginRight(2).
				MarginBottom(1)

	timestampStyle = lipgloss.NewStyle().
			Foreground(dimColor).
			MarginLeft(4)

	// Status bar style
	statusBarStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Background(bgColor).
			Padding(0, 1)

	statusKeyStyle = lipgloss.NewStyle().
			Foreground(accentColor).
			Bold(true)

	// Input styles
	inputStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(0, 1)

	// Title style
	titleStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			Padding(0, 1).
			MarginBottom(1)

	// Spinner style
	spinnerStyle = lipgloss.NewStyle().
			Foreground(accentColor)

	// Command suggestion styles
	suggestionStyle = lipgloss.NewStyle().
			Foreground(accentColor).
			Background(bgColor).
			Padding(0, 1).
			MarginLeft(2)

	suggestionBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(accentColor).
				Padding(0, 1).
				MarginLeft(2)

	commandSuccessStyle = lipgloss.NewStyle().
				Foreground(accentColor).
				Bold(true)

	commandInfoStyle = lipgloss.NewStyle().
				Foreground(dimColor)
)

// SlashCommand represents a command with metadata
type SlashCommand struct {
	Name        string
	Description string
	Handler     func(*model) tea.Cmd
}

// Available slash commands - populated in init()
var slashCommands []SlashCommand

func init() {
	slashCommands = []SlashCommand{
		{
			Name:        "/quit",
			Description: "Exit the application",
			Handler: func(m *model) tea.Cmd {
				return tea.Quit
			},
		},
		{
			Name:        "/exit",
			Description: "Exit the application (alias for /quit)",
			Handler: func(m *model) tea.Cmd {
				return tea.Quit
			},
		},
		{
			Name:        "/clear",
			Description: "Clear conversation history",
			Handler: func(m *model) tea.Cmd {
				m.messages = []ChatMessage{}
				m.viewport.SetContent(renderWelcome())
				m.commandMessage = commandSuccessStyle.Render("✓ Conversation cleared")
				return nil
			},
		},
		{
			Name:        "/help",
			Description: "Show available commands",
			Handler: func(m *model) tea.Cmd {
				// Generate help text
				var helpText strings.Builder
				helpText.WriteString("Available Slash Commands:\n\n")
				for _, cmd := range slashCommands {
					helpText.WriteString(fmt.Sprintf("  %s - %s\n", cmd.Name, cmd.Description))
				}
				helpText.WriteString("\nTip: Type / and press Tab to see command suggestions!")

				m.messages = append(m.messages, ChatMessage{
					Role:      "system",
					Content:   helpText.String(),
					Timestamp: time.Now(),
				})
				m.viewport.SetContent(m.renderMessages())
				m.viewport.GotoBottom()
				return nil
			},
		},
		{
			Name:        "/model",
			Description: "Display current model information",
			Handler: func(m *model) tea.Cmd {
				modelInfo := fmt.Sprintf("Current Model: %s\nBase URL: %s\nMessages: %d",
					ANTHROPIC_MODEL, ANTHROPIC_BASE_URL, len(m.messages))
				m.messages = append(m.messages, ChatMessage{
					Role:      "system",
					Content:   modelInfo,
					Timestamp: time.Now(),
				})
				m.viewport.SetContent(m.renderMessages())
				m.viewport.GotoBottom()
				return nil
			},
		},
	}
}

type ChatMessage struct {
	Role      string
	Content   string
	Timestamp time.Time
}

type model struct {
	genkit             *genkit.Genkit
	ctx                context.Context
	messages           []ChatMessage
	viewport           viewport.Model
	textarea           textarea.Model
	spinner            spinner.Model
	isGenerating       bool
	streamingContent   strings.Builder
	err                error
	ready              bool
	commandSuggestions []string
	showSuggestions    bool
	commandMessage     string
}

type streamChunkMsg string
type streamDoneMsg struct{}
type errMsg struct{ err error }

func initialModel(ctx context.Context, g *genkit.Genkit) model {
	// Initialize textarea for input
	ti := textarea.New()
	ti.Placeholder = "Type your message (\\+Ctrl+Enter for new line) or /help..."
	ti.Focus()
	ti.CharLimit = 2000
	ti.SetWidth(80)
	ti.SetHeight(3)
	ti.ShowLineNumbers = false

	// Disable the default InsertNewline binding (which uses "enter")
	// We'll handle Ctrl+Enter manually with backslash support
	ti.KeyMap.InsertNewline.SetEnabled(false)

	// Initialize viewport for messages
	vp := viewport.New(80, 20)
	vp.SetContent(renderWelcome())

	// Initialize spinner
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinnerStyle

	return model{
		genkit:             g,
		ctx:                ctx,
		messages:           []ChatMessage{},
		viewport:           vp,
		textarea:           ti,
		spinner:            s,
		isGenerating:       false,
		commandSuggestions: []string{},
		showSuggestions:    false,
		commandMessage:     "",
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
		m.spinner.Tick,
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
		spCmd tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.viewport.Width = msg.Width
		m.viewport.Height = msg.Height - 10 // Reserve space for input and status
		m.textarea.SetWidth(msg.Width - 4)
		m.ready = true
		m.viewport.SetContent(m.renderMessages())

	case tea.KeyMsg:
		// Handle special keys first
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "ctrl+l":
			// Clear messages
			m.messages = []ChatMessage{}
			m.viewport.SetContent(renderWelcome())
			m.commandMessage = ""
			return m, nil

		case "ctrl+enter":
			// Handle multi-line input with backslash support
			currentValue := m.textarea.Value()
			var newValue string

			// Check if the current value ends with backslash
			if strings.HasSuffix(currentValue, "\\") {
				// Remove trailing backslash and add newline
				newValue = strings.TrimSuffix(currentValue, "\\") + "\n"
			} else {
				// Just add newline
				newValue = currentValue + "\n"
			}

			m.textarea.SetValue(newValue)
			m.textarea.CursorEnd()
			return m, nil

		case "tab":
			// Handle tab autocomplete for slash commands
			input := m.textarea.Value()
			if strings.HasPrefix(input, "/") {
				return m.handleTabComplete(), nil
			}
			// Let textarea handle tab normally if not a command
			m.textarea, tiCmd = m.textarea.Update(msg)
			return m, tiCmd

		case "enter":
			if m.isGenerating {
				return m, nil
			}

			userInput := strings.TrimSpace(m.textarea.Value())
			if userInput == "" {
				return m, nil
			}

			// Clear command message and suggestions
			m.commandMessage = ""
			m.showSuggestions = false
			m.commandSuggestions = []string{}

			// Check if it's a slash command
			if strings.HasPrefix(userInput, "/") {
				cmd := m.executeCommand(userInput)
				m.textarea.Reset()
				return m, cmd
			}

			// Add user message
			m.messages = append(m.messages, ChatMessage{
				Role:      "user",
				Content:   userInput,
				Timestamp: time.Now(),
			})

			// Clear textarea
			m.textarea.Reset()

			// Start generating
			m.isGenerating = true
			m.streamingContent.Reset()
			m.viewport.SetContent(m.renderMessages())
			m.viewport.GotoBottom()

			return m, tea.Batch(
				m.spinner.Tick,
				m.generateResponse(userInput),
			)

		default:
			// Let textarea handle other keys
			m.textarea, tiCmd = m.textarea.Update(msg)

			// Update command suggestions as user types
			input := m.textarea.Value()
			if strings.HasPrefix(input, "/") && len(input) > 1 {
				m.updateCommandSuggestions(input)
			} else {
				m.showSuggestions = false
				m.commandSuggestions = []string{}
			}

			return m, tiCmd
		}

	case streamChunkMsg:
		m.streamingContent.WriteString(string(msg))
		m.viewport.SetContent(m.renderMessages())
		m.viewport.GotoBottom()

	case streamDoneMsg:
		// Add assistant message
		m.messages = append(m.messages, ChatMessage{
			Role:      "assistant",
			Content:   m.streamingContent.String(),
			Timestamp: time.Now(),
		})
		m.isGenerating = false
		m.streamingContent.Reset()
		m.viewport.SetContent(m.renderMessages())
		m.viewport.GotoBottom()

	case errMsg:
		m.err = msg.err
		m.isGenerating = false
		m.streamingContent.Reset()

	case spinner.TickMsg:
		m.spinner, spCmd = m.spinner.Update(msg)
		return m, spCmd
	}

	// Update viewport (textarea is updated in the KeyMsg handler above)
	m.viewport, vpCmd = m.viewport.Update(msg)

	return m, tea.Batch(vpCmd)
}

func (m *model) updateCommandSuggestions(input string) {
	input = strings.ToLower(input)
	var suggestions []string

	for _, cmd := range slashCommands {
		if strings.HasPrefix(strings.ToLower(cmd.Name), input) {
			suggestions = append(suggestions, cmd.Name)
		}
	}

	m.commandSuggestions = suggestions
	m.showSuggestions = len(suggestions) > 0
}

func (m model) handleTabComplete() tea.Model {
	input := m.textarea.Value()
	if !strings.HasPrefix(input, "/") {
		return m
	}

	inputLower := strings.ToLower(input)
	var matches []string

	// Find all matching commands
	for _, cmd := range slashCommands {
		if strings.HasPrefix(strings.ToLower(cmd.Name), inputLower) {
			matches = append(matches, cmd.Name)
		}
	}

	if len(matches) == 1 {
		// Single match: autocomplete
		m.textarea.SetValue(matches[0] + " ")
		m.showSuggestions = false
		m.commandSuggestions = []string{}
	} else if len(matches) > 1 {
		// Multiple matches: show suggestions
		m.commandSuggestions = matches
		m.showSuggestions = true
	}

	return m
}

func (m *model) executeCommand(input string) tea.Cmd {
	// Split command and args
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return nil
	}

	commandName := strings.ToLower(parts[0])

	// Find and execute command
	for _, cmd := range slashCommands {
		if strings.ToLower(cmd.Name) == commandName {
			return cmd.Handler(m)
		}
	}

	// Unknown command
	m.commandMessage = lipgloss.NewStyle().
		Foreground(warningColor).
		Render(fmt.Sprintf("⚠ Unknown command: %s (type /help for available commands)", commandName))
	return nil
}

func (m model) View() string {
	if !m.ready {
		return "\n  Initializing..."
	}

	var b strings.Builder

	// Title
	title := titleStyle.Render("✨ Claude Chat - Powered by Genkit")
	b.WriteString(title + "\n\n")

	// Viewport with messages
	b.WriteString(m.viewport.View() + "\n\n")

	// Input area
	if m.isGenerating {
		status := fmt.Sprintf("%s Generating response...", m.spinner.View())
		b.WriteString(spinnerStyle.Render(status) + "\n\n")
	}

	// Command suggestions
	if m.showSuggestions && len(m.commandSuggestions) > 0 {
		suggestionsText := "Suggestions: " + strings.Join(m.commandSuggestions, " ")
		b.WriteString(suggestionBoxStyle.Render(suggestionsText) + "\n")
	}

	b.WriteString(inputStyle.Render(m.textarea.View()) + "\n")

	// Command message
	if m.commandMessage != "" {
		b.WriteString("\n" + m.commandMessage)
	}

	b.WriteString("\n")

	// Status bar
	status := m.renderStatusBar()
	b.WriteString(status)

	// Error display
	if m.err != nil {
		errStyle := lipgloss.NewStyle().Foreground(errorColor)
		b.WriteString("\n" + errStyle.Render(fmt.Sprintf("Error: %v", m.err)))
	}

	return b.String()
}

func (m model) renderMessages() string {
	var b strings.Builder

	if len(m.messages) == 0 {
		return renderWelcome()
	}

	for _, msg := range m.messages {
		switch msg.Role {
		case "user":
			// User message
			header := userMessageStyle.Render("You")
			timestamp := timestampStyle.Render(msg.Timestamp.Format("15:04:05"))
			content := messageContentStyle.Render(msg.Content)

			b.WriteString(header + " " + timestamp + "\n")
			b.WriteString(content + "\n")

		case "assistant":
			// Assistant message
			header := assistantMessageStyle.Render("Claude")
			timestamp := timestampStyle.Render(msg.Timestamp.Format("15:04:05"))
			content := messageContentStyle.Render(msg.Content)

			b.WriteString(header + " " + timestamp + "\n")
			b.WriteString(content + "\n")

		case "system":
			// System message (commands)
			header := lipgloss.NewStyle().
				Foreground(textColor).
				Background(accentColor).
				Padding(0, 1).
				MarginTop(1).
				MarginLeft(2).
				Bold(true).
				Render("System")
			timestamp := timestampStyle.Render(msg.Timestamp.Format("15:04:05"))
			content := messageContentStyle.Render(msg.Content)

			b.WriteString(header + " " + timestamp + "\n")
			b.WriteString(content + "\n")
		}
	}

	// Show streaming content if generating
	if m.isGenerating && m.streamingContent.Len() > 0 {
		header := assistantMessageStyle.Render("Claude")
		timestamp := timestampStyle.Render(time.Now().Format("15:04:05"))
		content := messageContentStyle.Render(m.streamingContent.String() + "▊")

		b.WriteString(header + " " + timestamp + "\n")
		b.WriteString(content + "\n")
	}

	return b.String()
}

func (m model) renderStatusBar() string {
	modelInfo := statusKeyStyle.Render("Model: ") + "Claude Sonnet 4.5"
	msgCount := statusKeyStyle.Render("Messages: ") + fmt.Sprintf("%d", len(m.messages))
	help := statusKeyStyle.Render("Help: ") + "/help • \\+Ctrl+Enter=Newline • Ctrl+C=Quit"

	left := lipgloss.JoinHorizontal(lipgloss.Left, modelInfo, "  ", msgCount)
	right := help

	gap := max(0, m.viewport.Width-lipgloss.Width(left)-lipgloss.Width(right))

	return statusBarStyle.Render(left + strings.Repeat(" ", gap) + right)
}

func renderWelcome() string {
	welcome := lipgloss.NewStyle().
		Foreground(primaryColor).
		Bold(true).
		Render("Welcome to Claude Chat!")

	instructions := lipgloss.NewStyle().
		Foreground(dimColor).
		Render(`
Slash Commands:
  Type / and press Tab for autocomplete
  /help   - Show all available commands
  /quit   - Exit the application
  /clear  - Clear conversation history
`)

	return welcome + "\n" + instructions
}

func (m model) generateResponse(userInput string) tea.Cmd {
	return func() tea.Msg {
		chunks := make(chan string)
		errCh := make(chan error)

		go func() {
			_, err := genkit.Generate(m.ctx, m.genkit,
				ai.WithPrompt(userInput),
				ai.WithStreaming(func(ctx context.Context, chunk *ai.ModelResponseChunk) error {
					if chunk.Content != nil {
						for _, part := range chunk.Content {
							chunks <- part.Text
						}
					}
					return nil
				}),
			)
			if err != nil {
				errCh <- err
			}
			close(chunks)
		}()

		// Collect chunks
		var fullResponse strings.Builder
		for {
			select {
			case chunk, ok := <-chunks:
				if !ok {
					return streamDoneMsg{}
				}
				fullResponse.WriteString(chunk)
				return streamChunkMsg(chunk)
			case err := <-errCh:
				return errMsg{err: err}
			}
		}
	}
}

func main() {
	ctx := context.Background()

	// Validate API key
	if ANTHROPIC_API_KEY == "" {
		log.Fatal("ANTHROPIC_API_KEY environment variable is required")
	}

	// Initialize Genkit
	opts := []option.RequestOption{
		option.WithAPIKey(ANTHROPIC_API_KEY),
		option.WithBaseURL(ANTHROPIC_BASE_URL),
	}

	g := genkit.Init(ctx,
		genkit.WithPlugins(&openai.OpenAI{Opts: opts}),
		genkit.WithDefaultModel(ANTHROPIC_MODEL),
	)

	// Start Bubble Tea program
	p := tea.NewProgram(
		initialModel(ctx, g),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
