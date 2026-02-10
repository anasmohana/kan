package setup

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	DefaultModel       = "phi3:mini"
	DefaultOllamaHost  = "http://localhost:11434"
	OllamaDownloadBase = "https://ollama.com/download"
)

// Status holds the result of each detection check
type Status struct {
	OllamaBinaryFound bool
	OllamaBinaryPath  string
	OllamaRunning     bool
	OllamaHost        string
	ModelAvailable    bool
	ModelName         string
}

// Detect checks the current environment and returns what's available
func Detect() Status {
	host := os.Getenv("OLLAMA_HOST")
	if host == "" {
		host = DefaultOllamaHost
	}
	model := os.Getenv("KAN_MODEL")
	if model == "" {
		model = DefaultModel
	}

	s := Status{
		OllamaHost: host,
		ModelName:  model,
	}

	// Check if ollama binary exists in PATH
	path, err := exec.LookPath("ollama")
	if err == nil {
		s.OllamaBinaryFound = true
		s.OllamaBinaryPath = path
	}

	// Check if Ollama API is responding (works regardless of how it runs)
	s.OllamaRunning = pingOllama(host)

	// Check if the model is already pulled
	if s.OllamaRunning {
		s.ModelAvailable = isModelAvailable(host, model)
	}

	return s
}

// Print prints a human-readable status report
func (s Status) Print() {
	fmt.Println("KAN Setup Status")
	fmt.Println("────────────────────────────────")

	// Ollama binary
	if s.OllamaBinaryFound {
		fmt.Printf("  ✓ Ollama binary    %s\n", s.OllamaBinaryPath)
	} else {
		fmt.Println("  ✗ Ollama binary    not found in PATH")
	}

	// Ollama service
	if s.OllamaRunning {
		fmt.Printf("  ✓ Ollama service   running at %s\n", s.OllamaHost)
	} else {
		fmt.Printf("  ✗ Ollama service   not reachable at %s\n", s.OllamaHost)
	}

	// Model
	if s.ModelAvailable {
		fmt.Printf("  ✓ Model            %s (ready)\n", s.ModelName)
	} else if s.OllamaRunning {
		fmt.Printf("  ✗ Model            %s (not pulled yet)\n", s.ModelName)
	} else {
		fmt.Printf("  ? Model            %s (can't check — Ollama offline)\n", s.ModelName)
	}

	fmt.Println("────────────────────────────────")
}

// IsReady returns true if KAN can run as-is
func (s Status) IsReady() bool {
	return s.OllamaRunning && s.ModelAvailable
}

// Run performs the interactive setup, skipping steps that are already done
func Run() error {
	fmt.Println()
	fmt.Println("KAN Setup")
	fmt.Println("════════════════════════════════")
	fmt.Println()

	status := Detect()
	status.Print()
	fmt.Println()

	if status.IsReady() {
		fmt.Println("✓ Everything is ready. Run: ./kan")
		return nil
	}

	// Step 1: Install Ollama binary if missing
	if !status.OllamaBinaryFound {
		if err := installOllamaBinary(); err != nil {
			return fmt.Errorf("failed to install Ollama: %w", err)
		}
	}

	// Step 2: Start Ollama service if not running
	if !status.OllamaRunning {
		if err := startOllamaService(); err != nil {
			return fmt.Errorf("failed to start Ollama: %w", err)
		}
	}

	// Step 3: Pull the model if missing
	if !status.ModelAvailable {
		if err := pullModel(status.ModelName); err != nil {
			return fmt.Errorf("failed to pull model: %w", err)
		}
	}

	fmt.Println()
	fmt.Println("✓ Setup complete! Run: ./kan")
	return nil
}

// RunAirGapped prints instructions for air-gapped environments
func RunAirGapped() {
	model := os.Getenv("KAN_MODEL")
	if model == "" {
		model = DefaultModel
	}

	fmt.Println()
	fmt.Println("KAN Air-Gapped Setup Instructions")
	fmt.Println("════════════════════════════════════")
	fmt.Println()
	fmt.Println("Run these steps on an INTERNET-CONNECTED machine first:")
	fmt.Println()
	fmt.Println("  # 1. Download Ollama binary")
	switch runtime.GOOS {
	case "linux":
		fmt.Println("  curl -L https://ollama.com/download/ollama-linux-amd64 -o ollama")
	case "darwin":
		fmt.Println("  curl -L https://ollama.com/download/ollama-darwin -o ollama")
	case "windows":
		fmt.Println("  curl -L https://ollama.com/download/ollama-windows-amd64.exe -o ollama.exe")
	}
	fmt.Println()
	fmt.Printf("  # 2. Pull model and locate its files\n")
	fmt.Printf("  ollama pull %s\n", model)
	fmt.Println()
	fmt.Println("  # 3. Find model files")
	fmt.Println("  ls ~/.ollama/models/")
	fmt.Println()
	fmt.Println("Then transfer to your jumpbox via approved channel and run:")
	fmt.Println()
	fmt.Println("  # On jumpbox:")
	fmt.Println("  sudo mv ollama /usr/local/bin/ollama && sudo chmod 755 /usr/local/bin/ollama")
	fmt.Println("  mkdir -p ~/.ollama && mv models ~/.ollama/models")
	fmt.Println("  ollama serve &")
	fmt.Printf("  KAN_MODEL=%s ./kan\n", model)
	fmt.Println()
}

// ──────────────────────────────────────────────────────────
// Internal helpers
// ──────────────────────────────────────────────────────────

func pingOllama(host string) bool {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(host + "/api/version")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func isModelAvailable(host, model string) bool {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(host + "/api/tags")
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false
	}

	var result struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return false
	}

	for _, m := range result.Models {
		// Match exact name or name without tag (e.g. "phi3:mini" or "phi3")
		if m.Name == model || strings.HasPrefix(m.Name, strings.Split(model, ":")[0]) {
			return true
		}
	}
	return false
}

func installOllamaBinary() error {
	fmt.Println("Step 1: Installing Ollama binary...")

	switch runtime.GOOS {
	case "linux":
		fmt.Println("  Running official Ollama install script...")
		cmd := exec.Command("bash", "-c", "curl -fsSL https://ollama.com/install.sh | sh")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()

	case "darwin":
		// Check if brew is available
		if _, err := exec.LookPath("brew"); err == nil {
			fmt.Println("  Installing via Homebrew...")
			cmd := exec.Command("brew", "install", "ollama")
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			return cmd.Run()
		}
		// Manual download fallback
		return downloadOllamaBinaryDarwin()

	default:
		return fmt.Errorf("automatic install not supported on %s — install Ollama manually from https://ollama.com", runtime.GOOS)
	}
}

func downloadOllamaBinaryDarwin() error {
	fmt.Println("  Downloading Ollama binary for macOS...")
	url := "https://ollama.com/download/ollama-darwin"
	destDir := "/usr/local/bin"
	destPath := filepath.Join(destDir, "ollama")

	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return fmt.Errorf("cannot write to %s (try sudo): %w", destPath, err)
	}
	defer f.Close()

	if _, err := io.Copy(f, resp.Body); err != nil {
		return err
	}

	fmt.Printf("  ✓ Ollama installed at %s\n", destPath)
	return nil
}

func startOllamaService() error {
	fmt.Println("Step 2: Starting Ollama service...")

	// Check if systemd is available (Linux)
	if runtime.GOOS == "linux" {
		if _, err := exec.LookPath("systemctl"); err == nil {
			cmd := exec.Command("systemctl", "--user", "start", "ollama")
			if err := cmd.Run(); err == nil {
				fmt.Println("  ✓ Started via systemd")
				time.Sleep(2 * time.Second)
				return nil
			}
		}
	}

	// Fall back to running in background
	cmd := exec.Command("ollama", "serve")
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start ollama serve: %w", err)
	}

	// Wait for it to be ready
	fmt.Print("  Waiting for Ollama to start")
	for i := 0; i < 10; i++ {
		time.Sleep(1 * time.Second)
		fmt.Print(".")
		if pingOllama(DefaultOllamaHost) {
			fmt.Println(" ✓")
			return nil
		}
	}

	return fmt.Errorf("ollama started but not responding — check: ollama serve")
}

func pullModel(model string) error {
	fmt.Printf("Step 3: Pulling model %s (this may take a few minutes)...\n", model)
	fmt.Println("  Note: This requires internet access.")
	fmt.Println("  For air-gapped environments run: kan setup --offline")
	fmt.Println()

	cmd := exec.Command("ollama", "pull", model)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to pull %s: %w", model, err)
	}

	fmt.Printf("\n  ✓ Model %s ready\n", model)
	return nil
}
