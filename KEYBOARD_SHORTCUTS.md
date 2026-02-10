# KAN Keyboard Shortcuts

## Global (Always Available)

| Key | Action |
|-----|--------|
| `Ctrl+C` or `Esc` | Quit |
| `Ctrl+R` | Toggle READ-ONLY / WRITE mode |
| `Ctrl+D` | Toggle dry-run mode |

## When Typing a Query

| Key | Action |
|-----|--------|
| `Enter` | Send query to LLM |
| `Backspace` | Delete character |

## When a Command is Displayed

These work any time a command appears in the right panel:

| Key | Action |
|-----|--------|
| `Ctrl+E` | Explain — LLM explains what the command does |
| `Ctrl+B` | Modify — copies command into input field for editing |
| `Ctrl+X` | Copy — copies command to system clipboard |

## When Approval is Required (Mutating / Dangerous Commands)

| Key | Action |
|-----|--------|
| `y` | Execute the command |
| `n` | Cancel and clear the command |
| `Ctrl+E` | Explain (also works here) |
| `Ctrl+B` | Modify (also works here) |
| `Ctrl+X` | Copy (also works here) |

## Workflows

**Read-only query:**
```
Type query → Enter → Ctrl+E (explain) → Ctrl+X (copy to clipboard)
```

**Modify and retry:**
```
Type query → Enter → Ctrl+B → edit in input → Enter
```

**Mutating command:**
```
Type query → Enter → Ctrl+E (understand it) → y (approve) or n (cancel)
```

## Header Indicators

```
context: minikube | ns: default | mode: READ-ONLY | dry-run: true | ● ollama
                                       ↑                    ↑            ↑
                              Ctrl+R toggles       Ctrl+D toggles    green = connected
                                                                      red = offline
```

## Safety Indicators

| Indicator | Meaning | Needs Approval |
|-----------|---------|----------------|
| `✓ READ-ONLY` | Safe, no cluster changes | No |
| `⚠ MUTATING` | Modifies cluster state | Yes |
| `⚠ DANGEROUS` | Destructive, hard to undo | Yes + warning |

## Context Help (Bottom of Chat Panel)

KAN shows relevant shortcuts at the bottom of the chat depending on state:

- No command yet: `[Enter] send  [Ctrl+R] mode  [Ctrl+C] quit`
- Command ready: `[Enter] send  [Ctrl+E] explain  [Ctrl+B] modify  [Ctrl+X] copy`
- Awaiting approval: `[y] Execute  [n] Cancel  [Ctrl+E] Explain  [Ctrl+B] Modify  [Ctrl+X] Copy`

## Why These Keys?

- `Ctrl+E/B/X` — modifier keys prevent conflicts when typing queries like "delete", "create", "exec"
- `Ctrl+B` for modify — `Ctrl+M` is hijacked by most terminals (maps to Enter)
- `y`/`n` for approve/cancel — only active during approval prompt, safe as single keys there
