# KAN Changelog

## [Unreleased] - 2025-02-05

### Added
- **LLM Integration (Phase 2 Complete)**
  - Real command generation using Ollama
  - Async/non-blocking LLM calls
  - Smart prompt engineering for kubectl commands
  - Auto-generated explanations with `Ctrl+E`

- **Enhanced Keyboard Shortcuts**
  - `Ctrl+E` - Explain command (generates detailed explanation)
  - `Ctrl+M` - Modify command (copy to input for editing)
  - `Ctrl+X` - Copy command (visual confirmation)
  - Fixed: Now uses modifier keys to prevent typing conflicts

- **Security Features (Phase 1)**
  - Command validator with 3-tier classification
  - Policy engine with configurable rules
  - Audit logging system (JSON format)
  - Approval workflow for dangerous operations

- **TUI Features**
  - Split-pane interface (chat + command preview)
  - Color-coded danger indicators
  - Loading states during LLM processing
  - Context-sensitive help text
  - Read-only / Write mode toggle
  - Dry-run mode toggle

- **Documentation**
  - QUICKSTART.md - Get started in 5 minutes
  - KEYBOARD_SHORTCUTS.md - Complete reference
  - DEMO.md - Full demo script
  - SECURITY.md - Enterprise security documentation
  - ARCHITECTURE.md - Technical architecture

### Fixed
- **CRITICAL: Keyboard Conflict Bug**
  - Issue: Single keys (e, m, c) conflicted with typing queries
  - Example: Typing "delete" would trigger actions mid-word
  - Solution: Changed to modifier keys (Ctrl+E, Ctrl+M, Ctrl+X)
  - Impact: Users can now type freely without triggering actions

- **Approval Mode Logic**
  - Fixed: `y` and `n` now properly handle approval state
  - Fixed: Other keys work during approval without canceling

### Changed
- Keyboard shortcuts now use Ctrl modifier keys:
  - `e` → `Ctrl+E` (Explain)
  - `m` → `Ctrl+M` (Modify)
  - `c` → `Ctrl+X` (Copy)
- Help text updated to reflect new shortcuts
- All documentation updated with correct key bindings

### Project Status

#### ✅ Phase 1: Foundation (COMPLETE)
- [x] Project setup and dependencies
- [x] TUI skeleton with chat interface
- [x] Command preview panel
- [x] Keyboard navigation
- [x] Security validator
- [x] Audit logging
- [x] Policy engine

#### ✅ Phase 2: LLM Integration (COMPLETE)
- [x] Ollama client implementation
- [x] Prompt engineering for kubectl
- [x] Context-aware command generation
- [x] Async/non-blocking processing
- [x] Response parsing and validation
- [x] Explanation generation

#### 🔲 Phase 3: Execution Engine (TODO)
- [ ] kubectl command executor
- [ ] Real-time output streaming
- [ ] Error handling
- [ ] Rollback suggestions
- [ ] Command history

#### 🔲 Phase 4: Advanced Features (TODO)
- [ ] Multi-cluster support
- [ ] Command templates
- [ ] Explain mode (reverse)
- [ ] Team policy sharing
- [ ] Custom configurations

## Technical Improvements

### Performance
- Non-blocking LLM calls using goroutines + tea.Cmd
- Async message passing for responsive UI
- Efficient command classification using regex patterns

### Security
- Input validation prevents prompt injection
- Command validation blocks suspicious patterns
- Policy engine enforces organizational rules
- Complete audit trail in append-only log
- RBAC-aware (uses kubectl credentials)

### UX
- Modifier keys prevent typing conflicts
- Context-sensitive help text
- Loading indicators during processing
- Color-coded safety indicators
- Clear approval workflow

## Breaking Changes

None yet - this is initial release.

## Migration Guide

N/A - First release.

## Known Issues

1. **Command Execution Not Implemented**
   - Pressing `y` to approve shows: "Command execution not yet implemented"
   - Status: Planned for Phase 3
   - Workaround: Copy command with `Ctrl+X` and run manually

2. **Clipboard Copy is Visual Only**
   - `Ctrl+X` shows confirmation but doesn't actually copy to clipboard
   - Status: Requires clipboard library integration
   - Workaround: Use `Ctrl+M` to copy to input, then select/copy manually

3. **Ollama Model Required**
   - Requires Ollama running with a suitable model
   - Status: Documented in QUICKSTART.md
   - Workaround: `brew install ollama && ollama pull llama3.1:8b`

4. **Context/Namespace Detection**
   - Currently shows "unknown" and "default"
   - Status: Planned enhancement
   - Workaround: Manually specify in queries

## Dependencies

- Go 1.21+
- Ollama (local LLM)
- kubectl (Kubernetes CLI)
- Bubble Tea (TUI framework)
- Lipgloss (styling)

## Contributors

- Anas Almohana (initial implementation)
- Claude (AI pair programmer)

## License

MIT

---

## Upgrade Instructions

### From Nothing → v0.1.0

```bash
# Clone repository
git clone https://github.com/anasalmohana/kan
cd kan

# Install dependencies
go mod tidy

# Build
go build -o bin/kan ./cmd/kan

# Run
./bin/kan
```

## Feedback

Please report issues at: https://github.com/anasalmohana/kan/issues

---

**Next Release**: v0.2.0 (Phase 3 - Command Execution)
