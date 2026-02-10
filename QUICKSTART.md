# KAN Quick Start

## 1. Install

### From release (recommended)

```bash
# macOS Apple Silicon
curl -L https://github.com/anasalmohana/kan/releases/latest/download/kan-darwin-arm64 -o kan
chmod +x kan && sudo mv kan /usr/local/bin/kan

# macOS Intel
curl -L https://github.com/anasalmohana/kan/releases/latest/download/kan-darwin-amd64 -o kan
chmod +x kan && sudo mv kan /usr/local/bin/kan

# Linux
curl -L https://github.com/anasalmohana/kan/releases/latest/download/kan-linux-amd64 -o kan
chmod +x kan && sudo mv kan /usr/local/bin/kan
```

### From source

```bash
git clone https://github.com/anasalmohana/kan.git
cd kan
go build -o bin/kan ./cmd/kan
```

---

## 2. Setup

```bash
kan setup
```

This detects what's missing and installs it:
- Ollama binary (if not found)
- Starts Ollama service (if not running)
- Pulls `phi3:mini` model (if not pulled)

**Air-gapped / bank jumpbox:**
```bash
kan setup --offline    # prints exact transfer steps, no internet needed
```

---

## 3. Verify

```bash
kan status
```

Expected output:
```
KAN Setup Status
────────────────────────────────
  ✓ Ollama binary    /usr/local/bin/ollama
  ✓ Ollama service   running at http://localhost:11434
  ✓ Model            phi3:mini (ready)
────────────────────────────────
```

---

## 4. Run

```bash
kan
```

---

## What to Expect

On launch the header shows:
```
KAN — Kubernetes AI Native
context: unknown | ns: default | mode: READ-ONLY | dry-run: true | ● ollama
```

Type a natural language query, press `Enter`, and KAN generates the `kubectl` command:

```
> describe the nginx pod
→ kubectl describe pod nginx --namespace default   ✓ READ-ONLY

> restart the api deployment
→ kubectl rollout restart deployment/api --namespace default   ⚠ MUTATING
  [y] Execute  [n] Cancel  [Ctrl+E] Explain  [Ctrl+B] Modify
```

---

## Key Shortcuts

| Key | Action |
|-----|--------|
| `Enter` | Send query |
| `Ctrl+E` | Explain generated command |
| `Ctrl+B` | Copy command to input for editing |
| `Ctrl+X` | Copy command to clipboard |
| `Ctrl+R` | Toggle READ-ONLY / WRITE mode |
| `y` / `n` | Approve / cancel (mutating commands) |
| `Ctrl+C` | Quit |

---

## Configuration

No config file needed. Use environment variables:

```bash
KAN_MODEL=mistral kan
OLLAMA_HOST=http://10.0.0.5:11434 kan
```

---

## Audit Log

All queries, generated commands, approvals and rejections are logged:

```bash
cat ~/.kan/audit.log | jq
tail -f ~/.kan/audit.log | jq
```

---

## Troubleshooting

**TUI renders badly** — resize terminal to at least 120×30.

**Ollama offline (red indicator)** — run `ollama serve` or `kan setup`.

**Wrong model** — set `KAN_MODEL=phi3:mini` or run `ollama pull phi3:mini`.

---

See [KEYBOARD_SHORTCUTS.md](KEYBOARD_SHORTCUTS.md) for the full shortcut reference.
