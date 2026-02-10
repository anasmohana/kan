package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/anasalmohana/kan/internal/setup"
	"github.com/anasalmohana/kan/internal/tui"
)

func main() {
	// Handle subcommands before launching TUI
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "setup":
			offline := len(os.Args) > 2 && os.Args[2] == "--offline"
			if offline {
				setup.RunAirGapped()
				return
			}
			if err := setup.Run(); err != nil {
				fmt.Fprintf(os.Stderr, "setup error: %v\n", err)
				os.Exit(1)
			}
			return

		case "status":
			s := setup.Detect()
			s.Print()
			if !s.IsReady() {
				fmt.Println("Run: kan setup")
				os.Exit(1)
			}
			return

		case "help", "--help", "-h":
			printUsage()
			return

		default:
			fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
			printUsage()
			os.Exit(1)
		}
	}

	// Launch TUI
	m := tui.NewModel()
	p := tea.NewProgram(
		m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "KAN error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`KAN - Kubernetes AI Native

Usage:
  kan                    Launch the TUI
  kan setup              Install Ollama and pull default model (phi3:mini)
  kan setup --offline    Print air-gapped installation instructions
  kan status             Check if Ollama and model are ready

Environment variables:
  OLLAMA_HOST   Ollama endpoint (default: http://localhost:11434)
  KAN_MODEL     Model to use    (default: phi3:mini)

Examples:
  kan setup                          # First-time setup (needs internet)
  kan setup --offline                # Air-gapped / bank jumpbox instructions
  OLLAMA_HOST=http://10.0.0.5:11434 kan  # Use remote Ollama
  KAN_MODEL=mistral kan              # Use a different model`)
}
