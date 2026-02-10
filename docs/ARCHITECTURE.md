# KAN Architecture Documentation

## System Overview

KAN is a terminal-based Kubernetes assistant that bridges natural language and kubectl commands through a local LLM, with security and audit capabilities built-in.

## High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         User Terminal                        │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                    TUI Layer (Bubble Tea)                    │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ Chat View    │  │ Command Panel│  │ Status Header│      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                    Business Logic Layer                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ Query Parser │  │ LLM Client   │  │ State Manager│      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                      Security Layer                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │  Validator   │  │Policy Engine │  │Audit Logger  │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                    Execution Layer                           │
│  ┌──────────────┐  ┌──────────────┐                         │
│  │kubectl Exec  │  │Output Parser │                         │
│  └──────────────┘  └──────────────┘                         │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                   External Dependencies                      │
│  ┌──────────────┐  ┌──────────────┐                         │
│  │    Ollama    │  │   kubectl    │                         │
│  │   (binary)   │  │     (CLI)    │                         │
│  └──────────────┘  └──────────────┘                         │
└─────────────────────────────────────────────────────────────┘
```

## Component Breakdown

### 1. TUI Layer (`internal/tui`)

**Responsibility**: User interface and interaction handling

**Key Files**:
- `model.go`: Bubble Tea model — UI rendering, event handling, state management

**Key Features**:
- Split-pane layout (chat + command preview)
- Real-time command updates
- Color-coded danger indicators
- Keyboard shortcuts

**Dependencies**:
- `github.com/charmbracelet/bubbletea`: TUI framework
- `github.com/charmbracelet/lipgloss`: Styling

### 2. LLM Integration (`internal/llm`)

**Responsibility**: Communication with local Ollama instance

**Key Files**:
- `client.go`: HTTP client for Ollama API
- `prompts.go`: Prompt templates, engineering, and response parsing

**Flow**:
```
User Query → Prompt Engineering → Ollama API → Parse Response → Command
```

**Prompt Structure**:
```
System: You are a kubectl command generator. Given a natural language query,
        generate ONLY the kubectl command. No explanation.

Context: cluster-name
Namespace: default

User: show me failing pods
Assistant: kubectl get pods --field-selector=status.phase!=Running -n default
```

### 3. Security Layer

#### Validator (`pkg/validator`)

**Responsibility**: Command safety classification

**Algorithm**:
1. Parse kubectl command
2. Match against operation patterns (regex)
3. Classify: READ-ONLY / MUTATING / DANGEROUS
4. Return classification with explanation

**Patterns**:
- READ-ONLY: `get`, `describe`, `logs`, `top`
- MUTATING: `apply`, `create`, `scale`, `rollout`
- DANGEROUS: `delete --all`, `delete namespace`, `drain`

#### Policy Engine (`pkg/policy`)

**Responsibility**: Enforce organizational policies

**Configuration**: YAML-based policy file

**Checks**:
- Context whitelist/blacklist
- Namespace whitelist/blacklist
- Operation restrictions
- Custom regex patterns

**Example Policy**:
```yaml
mode: strict
contexts:
  allowed: [prod-cluster]
namespaces:
  denied: [kube-system]
operations:
  denied: [delete, drain]
```

#### Audit Logger (`internal/security`)

**Responsibility**: Tamper-evident audit trail

**Log Format**: JSON Lines (JSONL)

**Events Logged**:
- Query submission
- Command generation
- Approval/rejection
- Command execution
- Security violations
- Mode changes

**Log Location**: `~/.kan/audit.log` (configurable)

### 4. Execution Layer (`internal/executor`)

**Responsibility**: Safe kubectl command execution (planned)

**Features**:
- Dry-run mode
- Output streaming
- Error handling
- Timeout protection
- SIGINT handling

**Flow**:
```
Approved Command → Add --dry-run (if enabled) → exec.Command("kubectl", ...)
                → Stream output to TUI → Parse exit code → Audit log
```

## Data Flow

### Command Generation Flow

```
1. User types query
   ↓
2. TUI captures input
   ↓
3. Query sent to LLM client
   ↓
4. LLM generates command
   ↓
5. Validator classifies command
   ↓
6. Policy engine checks restrictions
   ↓
7. Audit logger records generation
   ↓
8. TUI displays command with classification
   ↓
9. User approves/rejects
   ↓
10. Executor runs command (if approved)
   ↓
11. Audit logger records execution
```

### Approval Workflow

```
┌─────────────┐
│   Command   │
│  Generated  │
└──────┬──────┘
       │
       ▼
┌─────────────┐     ┌──────────┐
│  READ-ONLY? │────►│  Execute │ (no approval needed)
└──────┬──────┘     └──────────┘
       │ No
       ▼
┌─────────────┐
│   Display   │
│   Warning   │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Wait for    │
│ User Input  │
└──────┬──────┘
       │
       ├─────────────┐
       │             │
       ▼             ▼
  [y] Execute   [n] Cancel
```

## Security Architecture

### Defense Layers

1. **Input Validation**: Prevent prompt injection
2. **Command Parsing**: Extract kubectl commands from LLM output
3. **Classification**: Determine danger level
4. **Policy Check**: Enforce organizational rules
5. **User Approval**: Human-in-the-loop for dangerous ops
6. **Audit Trail**: Complete logging of all actions
7. **RBAC**: Respect Kubernetes permissions

### Threat Mitigation

| Threat | Layer | Mitigation |
|--------|-------|------------|
| Prompt Injection | Input Validation | Sanitize user input |
| Malicious Command | Classification + Policy | Block dangerous patterns |
| Accidental Deletion | User Approval | Require explicit confirmation |
| Unauthorized Access | RBAC | Use existing kubectl credentials |
| No Audit Trail | Audit Logger | Log all activities |
| Policy Bypass | Policy Engine | Enforce at multiple layers |

## Technology Stack

### Core
- **Language**: Go 1.21+
- **TUI Framework**: Bubble Tea
- **Styling**: Lipgloss

### External Dependencies
- **LLM**: Ollama (local binary / systemd service)
- **Kubernetes**: kubectl CLI
- **Configuration**: YAML

### Future Considerations
- **LLM Options**: Support for other local LLMs (llama.cpp, etc.)
- **Config Format**: Support for TOML/JSON
- **Persistence**: SQLite for command history

## Module Structure

```
kan/
├── cmd/
│   └── kan/                 # Entry point
│       └── main.go
├── internal/                # Private application code
│   ├── tui/                # UI layer
│   │   └── model.go        # Bubble Tea model, rendering, keyboard handling
│   ├── llm/                # LLM integration
│   │   ├── client.go       # Ollama HTTP client
│   │   └── prompts.go      # Prompt engineering + response parsing
│   ├── security/           # Security components
│   │   └── audit.go
│   └── setup/              # Setup and health-check
│       └── setup.go        # Ollama detection, install, air-gap guide
├── pkg/                    # Public library code
│   ├── validator/          # Command validation
│   │   └── validator.go
│   └── policy/             # Policy engine
│       └── policy.go
├── configs/                # Configuration examples
│   └── policy.example.yaml
└── docs/                   # Documentation
    ├── SECURITY.md
    └── ARCHITECTURE.md
```

## Configuration Management

### Hierarchy (precedence order)

1. Environment variables (`OLLAMA_HOST`, `KAN_MODEL`)
2. Default values
3. `~/.kan/config.yaml` (planned)
4. Command-line flags (planned)

### Example Config Structure

```yaml
# ~/.kan/config.yaml
security:
  mode: strict
  policy_file: ~/.kan/policy.yaml
  audit_log: ~/.kan/audit.log

llm:
  provider: ollama
  endpoint: http://localhost:11434
  model: phi3:mini
  timeout: 30s

kubernetes:
  kubeconfig: ~/.kube/config
  context: ""  # empty = current context

ui:
  theme: dark
  show_timestamps: true
```

## Performance Considerations

### TUI Responsiveness
- Non-blocking LLM calls (use goroutines + tea.Cmd)
- Streaming output for long-running commands
- Debounced input (avoid excessive API calls)

### LLM Optimization
- Connection pooling to Ollama
- Request timeouts (30s default)
- Context caching (future)
- Prompt optimization for faster inference

### Memory Management
- Limit conversation history (last N messages)
- Stream large command outputs
- Clear audit log periodically (configurable retention)

## Testing Strategy

### Unit Tests
- Validator: Command classification accuracy
- Policy Engine: Rule enforcement
- Audit Logger: Log formatting and write

### Integration Tests
- TUI: Keyboard navigation and rendering
- LLM Client: Ollama communication
- Executor: Command execution and output parsing

### Security Tests
- Prompt injection attempts
- Policy bypass attempts
- Malicious command patterns
- Audit log tampering

### E2E Tests
- Full user workflows
- Error handling
- Edge cases (network failures, invalid commands)

## Future Enhancements

### Phase 2 (Complete)
- [x] Ollama integration
- [x] LLM prompt engineering
- [x] Async non-blocking command generation
- [x] Explanation generation

### Phase 3
- [ ] Command history with search
- [ ] Template library (common commands)
- [ ] Multi-cluster support
- [ ] Custom keybindings

### Phase 4
- [ ] Explain mode (command → explanation)
- [ ] Diff preview for apply operations
- [ ] Rollback suggestions
- [ ] Team policy sharing

### Phase 5
- [ ] Plugin system
- [ ] Custom LLM providers
- [ ] Web UI (optional)
- [ ] Metrics and analytics

## Debugging and Observability

### Log Levels
- `DEBUG`: Verbose LLM communication
- `INFO`: Command generation and execution
- `WARN`: Policy violations, retries
- `ERROR`: Failures, exceptions

### Debug Mode
```bash
KAN_DEBUG=1 ./bin/kan
```

Enables:
- LLM request/response logging
- Detailed error traces
- Performance metrics

### Metrics (future)
- Commands generated per session
- Approval rate (approved/rejected)
- LLM latency (p50, p95, p99)
- Policy violation rate

## Deployment Patterns

### Individual Developer
```bash
# Install
brew install kan  # (future)

# Configure
kan init

# Run
kan
```

### Team Deployment
```bash
# Shared policy file
git clone company/kan-policies
export KAN_POLICY_FILE=./kan-policies/production.yaml

# Run with company policies
kan
```

### Air-Gapped Environment
```bash
# On an internet-connected machine — get exact transfer instructions:
kan setup --offline

# The command prints steps to:
# 1. Download the Ollama binary for your platform
# 2. Download a model file (phi3:mini GGUF, ~2.3GB)
# 3. Transfer both to the air-gapped machine
# 4. Run: chmod +x ollama && sudo mv ollama /usr/local/bin/ollama
# 5. Run: OLLAMA_MODELS=/path/to/models ollama serve
# 6. Run: ./kan
```

## Maintenance

### Updating LLM Model
```bash
ollama pull phi3:mini
# or switch to a different model:
KAN_MODEL=llama3.1:8b kan
```

### Rotating Audit Logs
```bash
# Compress and archive old logs
gzip ~/.kan/audit.log
mv ~/.kan/audit.log.gz ~/.kan/archive/audit-$(date +%Y%m%d).log.gz
```

### Updating Policies
```bash
# Edit policy file
vim ~/.kan/policy.yaml

# Validate (future feature)
kan policy validate

# Reload (restart KAN)
```

---

Last Updated: 2025-02-05
Version: 1.0.0