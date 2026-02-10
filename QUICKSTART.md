# KAN Quick Start Guide

Get up and running with KAN in 5 minutes!

## Prerequisites

Make sure you have these installed:

```bash
# Verify installations
go version      # Go 1.21+
docker version  # Docker Desktop
kubectl version # kubectl CLI
```

## Installation

### Option 1: From Source (Current)

```bash
# Already done! You're in the kan directory
# Just build and run:
go build -o bin/kan ./cmd/kan
./bin/kan
```

### Option 2: Install Binary (Future)

```bash
# Download latest release
curl -L https://github.com/anasalmohana/kan/releases/latest/download/kan -o /usr/local/bin/kan
chmod +x /usr/local/bin/kan

# Or use Homebrew (future)
brew install kan
```

## First Run

### 1. Start the TUI

```bash
./bin/kan
```

You should see:

```
╭─────────────────────────────────────────────╮
│ KAN — Kubernetes AI Native                 │
│ context: unknown | ns: default | mode: READ│
╰─────────────────────────────────────────────╯
```

### 2. Try Some Queries

The TUI has a **stub LLM** right now (Ollama integration coming in Phase 2), but you can see the interface in action:

```
> show me failing pods
```

The right panel will display:
```
✓ READ-ONLY

kubectl get pods --field-selector=status.phase!=Running -n default
```

Try these queries:
- `show me failing pods`
- `restart the api deployment` (will show approval prompt)
- `delete the test pod` (will show danger warning)

### 3. Keyboard Shortcuts

**Global shortcuts:**
| Key | Action |
|-----|--------|
| `Enter` | Send query |
| `Ctrl+R` | Toggle READ-ONLY / WRITE mode |
| `Ctrl+D` | Toggle dry-run mode |
| `Ctrl+C` / `Esc` | Quit |

**When a command is displayed (works anytime!):**
| Key | Action |
|-----|--------|
| `Ctrl+E` | Explain command (generates explanation with LLM) |
| `Alt+M` | Modify - copy command to input for editing |
| `Alt+X` | Copy command to clipboard (Cmd+V to paste!) |

💡 **Mac Users:** `Alt` = `Option` key
💡 **Why Alt?** `Ctrl+M` conflicts with Enter on some terminals, `Alt` works everywhere!

**When approval is needed:**
| Key | Action |
|-----|--------|
| `y` | Execute command (Phase 3) |
| `n` | Cancel command |

📖 See [KEYBOARD_SHORTCUTS.md](KEYBOARD_SHORTCUTS.md) for complete reference.

## What Works Now (Phase 1 Complete)

✅ **TUI Interface**: Full split-pane UI with chat and command preview
✅ **Command Classification**: Automatic detection of READ-ONLY / MUTATING / DANGEROUS
✅ **Security Validator**: Pattern-based command safety checks
✅ **Approval Workflow**: Color-coded warnings for dangerous operations
✅ **Audit Logging**: JSON audit trail (when enabled)
✅ **Policy Engine**: Configurable security policies
✅ **Mode Toggles**: Read-only vs write mode, dry-run mode

## What's Coming Next

### Phase 2: LLM Integration (Next)
- 🔲 Ollama Docker setup
- 🔲 Real LLM command generation
- 🔲 Context-aware responses
- 🔲 Prompt engineering

### Phase 3: Execution
- 🔲 Actually run kubectl commands
- 🔲 Stream output back to TUI
- 🔲 Handle errors gracefully

## Configuration (Optional)

### Set Up Audit Logging

```bash
# Create config directory
mkdir -p ~/.kan

# Audit logging is enabled by default
# View logs:
tail -f ~/.kan/audit.log | jq
```

### Customize Security Policy

```bash
# Copy example policy
cp configs/policy.example.yaml ~/.kan/policy.yaml

# Edit for your environment
vim ~/.kan/policy.yaml
```

Example strict policy:
```yaml
mode: strict
approval:
  require_approval: true
  dry_run_default: true
namespaces:
  denied:
    - kube-system
operations:
  denied:
    - delete
    - drain
```

## Testing the Security Features

### 1. Test READ-ONLY Classification

```
> show me all pods
```

Should show: `✓ READ-ONLY` (green)

### 2. Test MUTATING Classification

```
> restart the api deployment
```

Should show: `⚠ MUTATING` (orange) + approval prompt

### 3. Test DANGEROUS Classification

```
> delete all pods
```

Should show: `⚠ DANGEROUS` (red) + stern warning

### 4. Test Mode Toggle

Press `Ctrl+R` to toggle between READ-ONLY and WRITE modes.

In READ-ONLY mode, only read operations are suggested.

## Understanding the UI

```
┌────────────────────────────────────────────────────┐
│ KAN — Kubernetes AI Native                         │ ← Header
│ context: minikube | ns: default | mode: READ       │ ← Status
└────────────────────────────────────────────────────┘

┌─────────────────────────┬─────────────────────────┐
│ Conversation History    │  Generated Command      │
│                         │                         │
│ 10:30:00 You: show pods │  ✓ READ-ONLY           │
│ 10:30:01 KAN: Command   │                         │
│           generated     │  kubectl get pods       │
│                         │  -n default             │
│                         │                         │
│ Ask (kubectl only):     │  [e] Explain            │
│ > _                     │  [m] Copy to input      │
│                         │                         │
│ [Enter] send [Esc] quit │                         │
└─────────────────────────┴─────────────────────────┘
```

## Troubleshooting

### TUI doesn't render correctly

Try resizing your terminal window. Minimum recommended: 120x30 characters.

### Build errors

```bash
# Clean and rebuild
go clean
go mod tidy
go build -o bin/kan ./cmd/kan
```

### Want to see audit logs

```bash
# Pretty-print JSON logs
cat ~/.kan/audit.log | jq

# Follow in real-time
tail -f ~/.kan/audit.log | jq
```

## Next Steps

1. **Read the docs**: Check out `docs/SECURITY.md` and `docs/ARCHITECTURE.md`
2. **Customize policy**: Edit `~/.kan/policy.yaml` for your environment
3. **Try it out**: Use KAN for common kubectl tasks
4. **Stay tuned**: Phase 2 (Ollama integration) coming soon!

## Getting Help

- **Documentation**: Check `/docs` folder
- **Issues**: Open a GitHub issue
- **Security**: See `docs/SECURITY.md` for reporting vulnerabilities

## Example Workflow

```bash
# 1. Start KAN
./bin/kan

# 2. Check pod status
> show me failing pods

# 3. Review the generated command
# (right panel shows: kubectl get pods --field-selector=...)

# 4. Once Ollama is integrated (Phase 2), it will:
#    - Generate smarter commands
#    - Understand complex queries
#    - Provide better context

# 5. Execute commands (Phase 3)
#    - Press 'y' to approve
#    - See real-time output
#    - Get audit trail
```

## Success Criteria

You'll know it's working when:

✅ TUI renders with split panels
✅ You can type queries and see them in history
✅ Commands appear in the right panel
✅ Color coding shows command safety level
✅ Ctrl+R toggles read/write mode
✅ Dangerous commands show warnings

---

**Current Status**: Phase 1 Complete - TUI + Security Foundation
**Next**: Phase 2 - Ollama LLM Integration

Enjoy using KAN! 🚀
