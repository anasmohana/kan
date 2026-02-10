package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/atotto/clipboard"
	"github.com/anasalmohana/kan/internal/llm"
	"github.com/anasalmohana/kan/pkg/validator"
)

// CommandType represents the danger level of a command
type CommandType int

const (
	CommandTypeUnknown CommandType = iota
	CommandTypeReadOnly
	CommandTypeMutating
	CommandTypeDangerous
)

// commandGeneratedMsg is sent when LLM finishes generating a command
type commandGeneratedMsg struct {
	result llm.CommandResult
	query  string
}

// explanationGeneratedMsg is sent when LLM finishes explaining a command
type explanationGeneratedMsg struct {
	explanation string
	err         error
}

// ollamaPingMsg is sent after the startup connectivity check
type ollamaPingMsg struct {
	err error
}

// Message represents a chat message
type Message struct {
	Sender    string    // "user" or "kan"
	Content   string
	Timestamp time.Time
}

// GeneratedCommand holds the LLM-generated command with metadata
type GeneratedCommand struct {
	Command     string
	Type        CommandType
	Explanation string
	Warning     string
}

// Model holds the application state
type Model struct {
	// Input and conversation
	input    string
	messages []Message

	// Generated command state
	currentCommand   *GeneratedCommand
	awaitingApproval bool
	isGenerating     bool

	// Kubernetes context
	context   string
	namespace string
	readOnly  bool

	// UI state
	width  int
	height int
	ready  bool

	// Security state
	auditEnabled bool
	dryRunMode   bool

	// LLM state
	llmClient   *llm.Client
	ollamaReady bool
	ollamaHost  string
	ollamaModel string
}

// NewModel creates a new TUI model with default values
func NewModel() Model {
	// Read config from env vars - works with any Ollama setup (service, Docker, remote)
	host := os.Getenv("OLLAMA_HOST")
	if host == "" {
		host = "http://localhost:11434"
	}
	model := os.Getenv("KAN_MODEL")
	if model == "" {
		model = "phi3:mini"
	}

	llmClient := llm.NewClient(host, model, 30*time.Second)

	return Model{
		messages: []Message{
			{
				Sender:    "kan",
				Content:   "Welcome to KAN - Kubernetes AI Native\nChecking Ollama connection...",
				Timestamp: time.Now(),
			},
		},
		context:      "unknown",
		namespace:    "default",
		readOnly:     true,
		auditEnabled: true,
		dryRunMode:   true,
		llmClient:    llmClient,
		ollamaHost:   host,
		ollamaModel:  model,
	}
}

// Init initializes the model and checks Ollama connectivity
func (m Model) Init() tea.Cmd {
	return func() tea.Msg {
		err := m.llmClient.Ping()
		return ollamaPingMsg{err: err}
	}
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case ollamaPingMsg:
		if msg.err != nil {
			m.ollamaReady = false
			m.addKanMessage(fmt.Sprintf(
				"Cannot connect to Ollama at %s\n\nRun one of:\n  kan setup            → auto-install everything\n  kan setup --offline  → air-gapped instructions\n  ollama serve         → if already installed\n\nOr point to a running instance:\n  OLLAMA_HOST=http://<host>:11434 kan",
				m.ollamaHost,
			))
		} else {
			m.ollamaReady = true
			m.addKanMessage(fmt.Sprintf("Connected to %s using model: %s\nAsk me anything about your cluster!", m.ollamaHost, m.ollamaModel))
		}
		return m, nil

	case explanationGeneratedMsg:
		// LLM finished generating explanation
		if msg.err != nil {
			m.addKanMessage(fmt.Sprintf("Error generating explanation: %v", msg.err))
		} else {
			m.addKanMessage("Explanation: " + msg.explanation)
			// Also update the current command's explanation
			if m.currentCommand != nil {
				m.currentCommand.Explanation = msg.explanation
			}
		}
		return m, nil

	case commandGeneratedMsg:
		// LLM finished generating command
		m.isGenerating = false

		if msg.result.Error != nil {
			m.addKanMessage(fmt.Sprintf("Error generating command: %v", msg.result.Error))
			m.currentCommand = nil
			return m, nil
		}

		// Validate the command
		if err := llm.ValidateCommand(msg.result.Command); err != nil {
			m.addKanMessage(fmt.Sprintf("Invalid command generated: %v", err))
			m.currentCommand = nil
			return m, nil
		}

		// Classify the command using the validator
		v := validator.NewValidator(!m.readOnly, !m.readOnly)
		validationResult := v.Validate(msg.result.Command)

		// Map validator type to our CommandType
		var cmdType CommandType
		switch validationResult.Type {
		case validator.CommandTypeReadOnly:
			cmdType = CommandTypeReadOnly
		case validator.CommandTypeMutating:
			cmdType = CommandTypeMutating
		case validator.CommandTypeDangerous:
			cmdType = CommandTypeDangerous
		default:
			cmdType = CommandTypeUnknown
		}

		// Create the generated command
		genCmd := &GeneratedCommand{
			Command:     msg.result.Command,
			Type:        cmdType,
			Explanation: msg.result.Explanation,
			Warning:     validationResult.Warning,
		}

		m.currentCommand = genCmd

		// If it's mutating or dangerous, require approval
		if cmdType == CommandTypeMutating || cmdType == CommandTypeDangerous {
			m.awaitingApproval = true
			m.addKanMessage("Command generated. Please review and approve.")
		} else {
			m.addKanMessage("Command generated (read-only).")
		}

		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		return m, nil

	case tea.KeyMsg:
		// Global keybindings
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "ctrl+r":
			// Toggle read-only mode
			m.readOnly = !m.readOnly
			m.addSystemMessage(fmt.Sprintf("Mode changed to: %s", m.getModeString()))
			return m, nil

		case "ctrl+d":
			// Toggle dry-run mode
			m.dryRunMode = !m.dryRunMode
			m.addSystemMessage(fmt.Sprintf("Dry-run mode: %v", m.dryRunMode))
			return m, nil

		// Modifier keys that work when there's a current command (approval or not)
		case "ctrl+e":
			if m.currentCommand != nil {
				if m.currentCommand.Explanation != "" {
					m.addKanMessage("Explanation: " + m.currentCommand.Explanation)
				} else {
					// If no explanation from LLM, generate one
					m.addKanMessage("Generating explanation...")
					return m, m.explainCommandAsync(m.currentCommand.Command)
				}
				return m, nil
			}

		case "ctrl+b":
			if m.currentCommand != nil {
				m.input = m.currentCommand.Command
				m.awaitingApproval = false
				m.addSystemMessage("✓ Command copied to input. Edit and press Enter.")
				return m, nil
			}

		case "ctrl+x":
			// Copy to system clipboard
			if m.currentCommand != nil {
				err := clipboard.WriteAll(m.currentCommand.Command)
				if err != nil {
					m.addSystemMessage("✗ Failed to copy to clipboard: " + err.Error())
				} else {
					m.addSystemMessage("✓ Command copied to clipboard! Use Cmd+V to paste.")
				}
				return m, nil
			}
		}

		// Command approval mode (only y/n require approval state)
		if m.awaitingApproval && m.currentCommand != nil {
			switch msg.String() {
			case "y", "Y":
				m.addSystemMessage("Command execution not yet implemented (Phase 3)")
				m.awaitingApproval = false
				return m, nil

			case "n", "N":
				m.addSystemMessage("Command cancelled")
				m.currentCommand = nil
				m.awaitingApproval = false
				return m, nil
			}
			// Don't return here - allow normal input to continue
		}

		// Normal input mode
		switch msg.String() {
		case "enter":
			if strings.TrimSpace(m.input) == "" {
				return m, nil
			}

			// Don't allow new queries while generating or if Ollama is not reachable
			if m.isGenerating {
				return m, nil
			}
			if !m.ollamaReady {
				m.addSystemMessage("Ollama is not connected. Start Ollama and restart KAN.")
				return m, nil
			}

			// Add user message
			query := m.input
			m.addUserMessage(query)

			// Clear input and set loading state
			m.input = ""
			m.isGenerating = true
			m.addKanMessage("Generating command...")

			// Trigger async LLM command generation
			return m, m.generateCommandAsync(query)

		case "backspace":
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
			return m, nil

		default:
			// Add character to input
			if len(msg.String()) == 1 {
				m.input += msg.String()
			}
			return m, nil
		}
	}

	return m, nil
}

// View renders the TUI
func (m Model) View() string {
	if !m.ready {
		return "Initializing KAN..."
	}

	return m.renderLayout()
}

// Helper methods

func (m *Model) addUserMessage(content string) {
	m.messages = append(m.messages, Message{
		Sender:    "user",
		Content:   content,
		Timestamp: time.Now(),
	})
}

func (m *Model) addKanMessage(content string) {
	m.messages = append(m.messages, Message{
		Sender:    "kan",
		Content:   content,
		Timestamp: time.Now(),
	})
}

func (m *Model) addSystemMessage(content string) {
	m.messages = append(m.messages, Message{
		Sender:    "system",
		Content:   content,
		Timestamp: time.Now(),
	})
}

func (m *Model) getModeString() string {
	if m.readOnly {
		return "READ-ONLY"
	}
	return "WRITE"
}

// generateCommandAsync returns a Cmd that generates a command asynchronously
func (m Model) generateCommandAsync(query string) tea.Cmd {
	return func() tea.Msg {
		// Call LLM to generate command
		result := m.llmClient.GenerateCommand(query, m.context, m.namespace)

		return commandGeneratedMsg{
			result: result,
			query:  query,
		}
	}
}

// explainCommandAsync generates an explanation for a command
func (m Model) explainCommandAsync(command string) tea.Cmd {
	return func() tea.Msg {
		prompt := fmt.Sprintf(`Explain what this kubectl command does in 1-2 clear sentences:

Command: %s

Explanation:`, command)

		explanation, err := m.llmClient.Generate(prompt)

		return explanationGeneratedMsg{
			explanation: strings.TrimSpace(explanation),
			err:         err,
		}
	}
}

func (m Model) renderLayout() string {
	// Header
	header := m.renderHeader()

	// Calculate available space
	headerHeight := lipgloss.Height(header)
	availableHeight := m.height - headerHeight - 4 // Reserve space for borders and padding

	// Main content area (split into left and right)
	leftWidth := (m.width - 6) * 60 / 100  // 60% for conversation
	rightWidth := (m.width - 6) * 40 / 100 // 40% for command panel

	conversationHeight := availableHeight - 5 // Reserve space for input
	commandHeight := availableHeight

	left := m.renderConversation(leftWidth, conversationHeight)
	right := m.renderCommandPanel(rightWidth, commandHeight)

	// Combine layout
	mainContent := lipgloss.JoinHorizontal(
		lipgloss.Top,
		left,
		right,
	)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		mainContent,
	)
}

func (m Model) renderHeader() string {
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("15")).
		Background(lipgloss.Color("63")).
		Padding(0, 2)

	metaStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	title := headerStyle.Render("KAN — Kubernetes AI Native")

	mode := m.getModeString()
	modeColor := lipgloss.Color("34") // Green for read-only
	if !m.readOnly {
		modeColor = lipgloss.Color("196") // Red for write mode
	}

	modeStyle := lipgloss.NewStyle().
		Foreground(modeColor).
		Bold(true)

	ollamaStatus := lipgloss.NewStyle().Foreground(lipgloss.Color("34")).Render("● ollama")
	if !m.ollamaReady {
		ollamaStatus = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("○ ollama offline")
	}

	meta := metaStyle.Render(fmt.Sprintf(
		"context: %s | ns: %s | mode: %s | dry-run: %v | %s",
		m.context,
		m.namespace,
		modeStyle.Render(mode),
		m.dryRunMode,
		ollamaStatus,
	))

	return lipgloss.JoinVertical(lipgloss.Left, title, meta) + "\n"
}

func (m Model) renderConversation(width, height int) string {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(1).
		Width(width).
		Height(height)

	userStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("39")).
		Bold(true)

	kanStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("208")).
		Bold(true)

	systemStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Italic(true)

	timeStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Faint(true)

	var lines []string

	// Render messages
	for _, msg := range m.messages {
		timeStr := timeStyle.Render(msg.Timestamp.Format("15:04:05"))

		switch msg.Sender {
		case "user":
			lines = append(lines, fmt.Sprintf("%s %s: %s",
				timeStr,
				userStyle.Render("You"),
				msg.Content))

		case "kan":
			lines = append(lines, fmt.Sprintf("%s %s: %s",
				timeStr,
				kanStyle.Render("KAN"),
				msg.Content))

		case "system":
			lines = append(lines, fmt.Sprintf("%s %s",
				timeStr,
				systemStyle.Render("→ "+msg.Content)))
		}
	}

	// Limit to visible lines
	content := strings.Join(lines, "\n")

	// Add input area
	inputStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("245"))

	helpText := "[Enter] send  [Ctrl+R] mode  [Ctrl+C] quit"
	if m.currentCommand != nil {
		helpText = "[Enter] send  [Ctrl+E] explain  [Ctrl+B] modify  [Ctrl+X] copy"
	}

	input := "\n\n" + inputStyle.Render("Ask (kubectl only):") +
		"\n> " + m.input +
		"\n" + lipgloss.NewStyle().Faint(true).Render(helpText)

	return boxStyle.Render(content + input)
}

func (m Model) renderCommandPanel(width, height int) string {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(1).
		Width(width).
		Height(height)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("15"))

	// Show loading state
	if m.isGenerating {
		loadingStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Italic(true)

		content := titleStyle.Render("Generated Command") + "\n\n" +
			loadingStyle.Render("⏳ Generating command with LLM...\n\nThis may take a few seconds.")

		return boxStyle.Render(content)
	}

	if m.currentCommand == nil {
		emptyStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Italic(true)

		content := titleStyle.Render("Generated Command") + "\n\n" +
			emptyStyle.Render("No command generated yet.\nAsk a question to get started.")

		return boxStyle.Render(content)
	}

	// Command type indicator
	var typeIndicator string
	var typeColor lipgloss.Color

	switch m.currentCommand.Type {
	case CommandTypeReadOnly:
		typeIndicator = "✓ READ-ONLY"
		typeColor = lipgloss.Color("34") // Green

	case CommandTypeMutating:
		typeIndicator = "⚠ MUTATING"
		typeColor = lipgloss.Color("214") // Orange

	case CommandTypeDangerous:
		typeIndicator = "⚠ DANGEROUS"
		typeColor = lipgloss.Color("196") // Red
	}

	typeStyle := lipgloss.NewStyle().
		Foreground(typeColor).
		Bold(true)

	// Build content
	var content strings.Builder
	content.WriteString(titleStyle.Render("Generated Command") + "\n")
	content.WriteString(typeStyle.Render(typeIndicator) + "\n\n")

	// Command
	cmdStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("15")).
		Background(lipgloss.Color("236")).
		Padding(1).
		Width(width - 4)

	content.WriteString(cmdStyle.Render(m.currentCommand.Command) + "\n\n")

	// Warning if present
	if m.currentCommand.Warning != "" {
		warningStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

		content.WriteString(warningStyle.Render("⚠ " + m.currentCommand.Warning) + "\n\n")
	}

	// Actions
	if m.awaitingApproval {
		actionStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("245"))

		content.WriteString(actionStyle.Render(
			"[y] Execute  [n] Cancel\n[Ctrl+E] Explain  [Ctrl+B] Modify  [Ctrl+X] Copy"))
	} else {
		hintStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Faint(true)

		content.WriteString(hintStyle.Render(
			"[Ctrl+E] Explain  [Ctrl+B] Modify  [Ctrl+X] Copy"))
	}

	return boxStyle.Render(content.String())
}
