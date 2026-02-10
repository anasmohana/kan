# KAN - Kubernetes AI Native

A secure, offline-first Kubernetes TUI that uses local LLM to translate natural language into kubectl commands.

## Overview

KAN is a k9s-inspired terminal UI that helps DevOps engineers interact with Kubernetes clusters using natural language. Unlike cloud-based AI tools, KAN runs **100% locally** using Ollama, ensuring your cluster data never leaves your machine.

### Key Features

- **Natural Language Interface**: "show me failing pods" → `kubectl get pods --field-selector=status.phase!=Running`
- **Offline-First**: Local LLM via Ollama (no internet required)
- **Security-First Design**:
  - Command validation and classification (read-only vs mutating)
  - Approval workflow with danger warnings
  - Audit logging for compliance
  - Dry-run mode by default
  - RBAC-aware operations
- **Production-Ready**: Built for enterprise environments with security controls
- **Learning Tool**: See kubectl commands in real-time, learn as you go

## Architecture

```
┌─────────────────┐
│   User Input    │  Natural language query
└────────┬────────┘
         │
┌────────▼────────┐
│   TUI Layer     │  Bubble Tea interface
└────────┬────────┘
         │
┌────────▼────────┐
│  LLM Processor  │  Ollama (local)
└────────┬────────┘
         │
┌────────▼────────┐
│  Validator      │  Security checks
└────────┬────────┘
         │
┌────────▼────────┐
│  kubectl exec   │  With user approval
└─────────────────┘
```

## Security Features

1. **Command Classification**: Automatic detection of read-only vs mutating operations
2. **Approval Workflow**: Color-coded danger warnings for destructive commands
3. **Audit Trail**: Append-only log of all queries and generated commands
4. **Policy Engine**: Configurable allow/deny rules per environment
5. **Dry-Run First**: Preview changes before applying
6. **Context Isolation**: Namespace and context restrictions
7. **Prompt Injection Protection**: Input sanitization and validation

## Prerequisites (macOS)

Install Homebrew if you don't have it:

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

Install required tools:

```bash
brew install git go kubectl
brew install --cask docker
```

Start Docker Desktop and verify:

```bash
docker version
go version
kubectl version --client
```

## Quick Start

### 1. Initialize the Project

```bash
# Clone or create the repo
mkdir -p kan && cd kan
git init
go mod init github.com/<your-org>/kan

# Create .gitignore
cat > .gitignore <<'EOF'
.DS_Store
bin/
dist/
*.log
.kan/
audit.log
EOF
```

### 2. Install Dependencies

```bash
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/lipgloss@latest
go get github.com/charmbracelet/bubbles@latest
```

### 3. Create Project Structure

```bash
mkdir -p cmd/kan
mkdir -p internal/{tui,llm,security,executor}
mkdir -p pkg/{validator,policy}
mkdir -p configs
```

### 4. Run the TUI Skeleton

```bash
# Build and run
go build -o bin/kan ./cmd/kan
./bin/kan
```

## Development Roadmap

### Phase 1: Foundation (Current)
- [x] Project setup and dependencies
- [ ] TUI skeleton with chat interface
- [ ] Basic command preview panel
- [ ] Keyboard navigation and controls
- [ ] Context/namespace display

### Phase 2: Security Layer
- [ ] Command validator (read vs write operations)
- [ ] Security policy engine
- [ ] Audit logging system
- [ ] Approval workflow UI
- [ ] Dry-run mode implementation

### Phase 3: LLM Integration
- [ ] Ollama Docker setup
- [ ] LLM prompt engineering for kubectl
- [ ] Context-aware command generation
- [ ] Error handling and retries
- [ ] Response parsing and validation

### Phase 4: Execution Engine
- [ ] kubectl command executor
- [ ] Real-time output streaming
- [ ] Error handling and user feedback
- [ ] Rollback suggestions
- [ ] Command history

### Phase 5: Advanced Features
- [ ] Multi-cluster support
- [ ] Command templates library
- [ ] Explain mode (reverse: command → explanation)
- [ ] Team sharing of safe patterns
- [ ] Custom policy configurations
- [ ] Metrics and usage analytics

## Project Structure

```
kan/
├── cmd/
│   └── kan/
│       └── main.go              # Entry point
├── internal/
│   ├── tui/                     # Bubble Tea UI
│   │   ├── model.go
│   │   ├── views.go
│   │   └── update.go
│   ├── llm/                     # Ollama integration
│   │   ├── client.go
│   │   └── prompts.go
│   ├── security/                # Security layer
│   │   ├── validator.go
│   │   ├── audit.go
│   │   └── classifier.go
│   └── executor/                # kubectl executor
│       ├── runner.go
│       └── parser.go
├── pkg/
│   ├── validator/               # Command validation
│   └── policy/                  # Policy engine
├── configs/
│   ├── policy.yaml              # Security policies
│   └── prompts.yaml             # LLM prompts
└── docs/
    ├── SECURITY.md
    └── ARCHITECTURE.md
```

## Configuration

Create `~/.kan/config.yaml`:

```yaml
security:
  mode: strict                    # strict, normal, permissive
  audit_log: ~/.kan/audit.log
  require_approval: true
  dry_run_default: true

llm:
  provider: ollama
  model: codellama:13b
  endpoint: http://localhost:11434
  timeout: 30s

kubernetes:
  allowed_contexts: []            # empty = all
  allowed_namespaces: []          # empty = all
  denied_operations:
    - delete
    - drop
    - remove
```

## Usage Examples

```
You: show me failing pods in production namespace
KAN: Generated command (READ-ONLY ✓):
     kubectl get pods -n production --field-selector=status.phase!=Running

You: restart the api deployment
KAN: Generated command (⚠️  MUTATING - REQUIRES APPROVAL):
     kubectl rollout restart deployment/api -n production

     [y] Execute  [n] Cancel  [e] Explain  [m] Modify
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup and guidelines.

## Security

This tool is designed for enterprise environments. See [SECURITY.md](docs/SECURITY.md) for:
- Threat model
- Security controls
- Audit requirements
- Incident response

## License

MIT License - See [LICENSE](LICENSE) for details.

## Acknowledgments

- Inspired by [k9s](https://k9scli.io/)
- Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- Powered by [Ollama](https://ollama.ai/)