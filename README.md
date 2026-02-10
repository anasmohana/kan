# KAN — Kubernetes AI Native

A secure, offline-first Kubernetes TUI that uses a local LLM to translate natural language into `kubectl` commands.

> **No cloud. No API keys. Your cluster data never leaves your machine.**

---

## Install

### macOS

```bash
# Apple Silicon
curl -L https://github.com/anasalmohana/kan/releases/latest/download/kan-darwin-arm64 -o kan
chmod +x kan && sudo mv kan /usr/local/bin/kan

# Intel
curl -L https://github.com/anasalmohana/kan/releases/latest/download/kan-darwin-amd64 -o kan
chmod +x kan && sudo mv kan /usr/local/bin/kan
```

### Linux (Server / Jumpbox)

```bash
curl -L https://github.com/anasalmohana/kan/releases/latest/download/kan-linux-amd64 -o kan
chmod +x kan && sudo mv kan /usr/local/bin/kan
```

### Air-Gapped / Bank Jumpbox

```bash
# On an internet-connected machine — get exact transfer instructions:
kan setup --offline

# After transferring the binary to your jumpbox:
chmod +x kan && sudo mv kan /usr/local/bin/kan
kan status
kan
```

### First-Time Setup

```bash
kan setup      # installs Ollama + pulls default model (phi3:mini)
kan            # launch
```

---

## What It Does

You type natural language. KAN generates the `kubectl` command, classifies its danger level, and requires your approval before anything mutating runs.

```
You:  describe the nginx pod
KAN:  kubectl describe pod nginx --namespace default   ✓ READ-ONLY

You:  restart the api deployment
KAN:  kubectl rollout restart deployment/api --namespace default   ⚠ MUTATING
      [y] Execute  [n] Cancel  [Ctrl+E] Explain  [Ctrl+B] Modify
```

---

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `Enter` | Send query |
| `Ctrl+E` | Explain the generated command (uses LLM) |
| `Ctrl+B` | Copy command to input for editing |
| `Ctrl+X` | Copy command to clipboard |
| `Ctrl+R` | Toggle READ-ONLY / WRITE mode |
| `Ctrl+D` | Toggle dry-run mode |
| `y` / `n` | Approve / cancel (mutating commands only) |
| `Ctrl+C` | Quit |

---

## Security

### Command Classification

Every generated command is automatically classified before you see it:

| Level | Indicator | Examples | Approval |
|-------|-----------|----------|----------|
| Safe | `✓ READ-ONLY` | `get`, `describe`, `logs`, `top` | Not required |
| Caution | `⚠ MUTATING` | `scale`, `rollout restart`, `apply` | Required |
| Danger | `⚠ DANGEROUS` | `delete --all`, `drain`, `delete namespace` | Required + warning |

### Other Controls

- **Local LLM only** — Ollama runs on your machine, zero network calls to any AI service
- **Audit log** — every query, generated command, approval and rejection written to `~/.kan/audit.log`
- **Policy engine** — configurable namespace/context/operation restrictions via `~/.kan/policy.yaml`
- **READ-ONLY mode by default** — switch to WRITE mode explicitly with `Ctrl+R`
- **Dry-run mode** — enabled by default for mutating commands

---

## Configuration

KAN is configured via environment variables — no config file required.

| Variable | Default | Description |
|----------|---------|-------------|
| `OLLAMA_HOST` | `http://localhost:11434` | Ollama endpoint |
| `KAN_MODEL` | `phi3:mini` | LLM model to use |

```bash
# Examples
KAN_MODEL=mistral kan
OLLAMA_HOST=http://10.0.0.5:11434 KAN_MODEL=llama3.1:8b kan
```

### Recommended Models

| Model | Size | RAM | Best For |
|-------|------|-----|----------|
| `phi3:mini` | 2.3 GB | 4 GB | Default — fast on CPU, great accuracy |
| `llama3.1:8b` | 4.9 GB | 8 GB | Higher quality responses |
| `mistral` | 4.1 GB | 8 GB | Good alternative |

---

## Commands

```bash
kan                    # Launch TUI
kan setup              # Install Ollama + pull phi3:mini (needs internet)
kan setup --offline    # Print air-gapped transfer instructions
kan status             # Check if Ollama and model are ready
kan --help             # Show usage
```

---

## Project Structure

```
kan/
├── cmd/kan/
│   └── main.go                  # Entry point + subcommands
├── internal/
│   ├── tui/
│   │   └── model.go             # Bubble Tea UI, keyboard handling
│   ├── llm/
│   │   ├── client.go            # Ollama HTTP client
│   │   └── prompts.go           # Prompt engineering + response parsing
│   ├── security/
│   │   └── audit.go             # Audit logging (JSON)
│   └── setup/
│       └── setup.go             # Ollama detection, install, air-gap guide
├── pkg/
│   ├── validator/
│   │   └── validator.go         # Command safety classification
│   └── policy/
│       └── policy.go            # Policy engine
├── configs/
│   └── policy.example.yaml      # Security policy template
├── docs/
│   ├── SECURITY.md
│   └── ARCHITECTURE.md
├── .github/workflows/
│   └── release.yml              # Builds Linux + macOS binaries on tag push
└── LICENSE                      # MIT
```

---

## Build from Source

```bash
git clone https://github.com/anasalmohana/kan.git
cd kan
go build -o bin/kan ./cmd/kan
./bin/kan setup
./bin/kan
```

Requires Go 1.21+.

---

## Roadmap

- [x] TUI with split-pane chat + command preview
- [x] Ollama LLM integration (async, non-blocking)
- [x] Command safety classification (read / mutating / dangerous)
- [x] Approval workflow with color-coded warnings
- [x] Audit logging
- [x] Policy engine
- [x] `kan setup` — auto-install Ollama + model
- [x] `kan setup --offline` — air-gapped jumpbox instructions
- [x] GitHub Actions release pipeline (Linux + macOS binaries)
- [ ] kubectl command execution with output streaming
- [ ] Command history
- [ ] Multi-cluster support
- [ ] Explain mode (command → plain English)

---

## Security

See [docs/SECURITY.md](docs/SECURITY.md) for threat model, audit requirements, and compliance notes (SOC 2, PCI-DSS, HIPAA).

---

## License

MIT — see [LICENSE](LICENSE).

---

## Acknowledgments

- Inspired by [k9s](https://k9scli.io/)
- Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- Powered by [Ollama](https://ollama.ai/)
