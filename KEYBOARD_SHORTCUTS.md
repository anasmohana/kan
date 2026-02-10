# KAN Keyboard Shortcuts

Quick reference for all keyboard shortcuts in KAN.

## Global Shortcuts (Available Anytime)

| Key | Action | Description |
|-----|--------|-------------|
| `Ctrl+C` or `Esc` | Quit | Exit KAN |
| `Ctrl+R` | Toggle Mode | Switch between READ-ONLY and WRITE mode |
| `Ctrl+D` | Toggle Dry-Run | Enable/disable dry-run mode |

## Input Mode (When Typing)

| Key | Action | Description |
|-----|--------|-------------|
| `Enter` | Send Query | Send your question to the LLM |
| `Backspace` | Delete | Delete previous character |

## Command Available (After Generation)

These shortcuts work **anytime a command is displayed** in the right panel:

| Key | Action | Description |
|-----|--------|-------------|
| `Ctrl+E` | Explain | Get detailed explanation of the command |
| `Alt+M` (or `Ctrl+M`) | Modify | Copy command to input for editing |
| `Alt+X` (or `Ctrl+X`) | Copy | Copy command to system clipboard (real copy!) |

**Why Alt keys?**
- `Ctrl+M` can conflict with Enter on some terminals
- `Alt` (Option on Mac) works reliably across all systems
- Both `Ctrl` and `Alt` are supported for flexibility
- No conflicts with typing letters in your queries!

## Approval Mode (For Mutating/Dangerous Commands)

When a command requires approval, these additional shortcuts are available:

| Key | Action | Description |
|-----|--------|-------------|
| `y` | Execute | Approve and execute the command (Phase 3) |
| `n` | Cancel | Reject and clear the command |

Note: `e`, `m`, and `c` also work during approval mode.

## Usage Examples

### Example 1: Basic Query Flow

```
1. Type: "show me all pods"
2. Press Enter → LLM generates command
3. Command appears in right panel (READ-ONLY ✓)
4. Press Ctrl+E → Get explanation
5. Press Ctrl+M → Copy to input to modify
6. Edit and press Enter → Generate new command
```

### Example 2: Dangerous Command Flow

```
1. Type: "delete all failed pods"
2. Press Enter → LLM generates command
3. Command appears with warning (⚠ DANGEROUS)
4. Press Ctrl+E → Understand what it does
5. Press 'y' → Approve execution (or 'n' to cancel)
```

### Example 3: Read-Only Command

```
1. Type: "list services in production"
2. Press Enter → LLM generates command
3. Command appears (READ-ONLY ✓)
4. Press Ctrl+X → Copy for use elsewhere
   (No approval needed for read-only)
```

## Tips

### Workflow Optimization

- **Quick Edits**: Press `m` instead of retyping similar commands
- **Learn kubectl**: Press `e` to understand what each command does
- **Safety First**: Toggle READ-ONLY mode (`Ctrl+R`) when exploring

### Common Patterns

```
Query → [Enter] → Review → [Ctrl+E] Explain → [Ctrl+M] Modify → [Enter] → ...
```

Or for execution (Phase 3):

```
Query → [Enter] → Review → [Ctrl+E] Explain → [y] Execute
```

## Mode Indicators

### Header Status Bar

```
context: minikube | ns: default | mode: READ-ONLY | dry-run: true
                                      ↑                     ↑
                            Toggle with Ctrl+R    Toggle with Ctrl+D
```

### Command Safety Indicators

| Indicator | Meaning | Approval Required |
|-----------|---------|------------------|
| `✓ READ-ONLY` | Safe, no changes | No |
| `⚠ MUTATING` | Modifies cluster state | Yes (in WRITE mode) |
| `⚠ DANGEROUS` | Destructive operation | Always |

## Context Help

The bottom of the chat panel shows context-sensitive hints:

- **No command**: `[Enter] send  [Ctrl+R] mode  [Ctrl+C] quit`
- **Command ready**: `[Enter] send  [Ctrl+E] explain  [Ctrl+M] modify  [Ctrl+C] quit`
- **Awaiting approval**: `[y] Execute  [n] Cancel  [Ctrl+E] Explain  [Ctrl+M] Modify  [Ctrl+X] Copy`

## Troubleshooting

### "Nothing happens when I press Ctrl+E"

- Make sure a command is visible in the right panel
- The shortcut works anytime a command is displayed

### "I want to type 'create' or 'delete' but it's triggering actions"

- **Fixed!** Now uses `Ctrl+E`, `Ctrl+M`, `Ctrl+X` with modifier keys
- You can type any letters freely in your queries
- No more conflicts!

### "'y' doesn't execute the command"

- Command execution is Phase 3 (coming soon)
- Currently shows: "Command execution not yet implemented"

## Future Shortcuts (Planned)

Phase 3 and beyond:

- `h` - Show command history
- `↑`/`↓` - Navigate command history
- `/` - Search conversation
- `?` - Show this help in TUI
- `Ctrl+L` - Clear screen
- `Tab` - Auto-complete (future)

---

**Tip**: Keep this file open in another terminal while using KAN!

```bash
# In terminal 1:
./bin/kan

# In terminal 2:
cat KEYBOARD_SHORTCUTS.md
# or
less KEYBOARD_SHORTCUTS.md
```
