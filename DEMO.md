# KAN Demo Guide

This guide walks you through a complete demo of KAN's capabilities.

## Prerequisites

```bash
# Make sure everything is running:
ollama list          # Check Ollama models
kubectl version      # Check kubectl
./bin/kan --version  # Check KAN (future)
```

## Demo Scenario: Troubleshooting a Production Issue

### Act 1: Discovery (Read-Only Commands)

**Start KAN:**
```bash
./bin/kan
```

**Query 1: Check pod status**
```
> show me all pods
```
- ⏳ Wait for LLM to generate command (2-3 seconds)
- ✓ See: `kubectl get pods --namespace default` (READ-ONLY)
- Press `Ctrl+E` to see explanation
- Notice: No approval needed for read-only commands

**Query 2: Find problematic pods**
```
> get pods that are failing or not running
```
- See: `kubectl get pods --field-selector=status.phase!=Running --namespace default`
- Press `Ctrl+M` to copy to input
- Edit namespace: `kubectl get pods --field-selector=status.phase!=Running --namespace production`
- Press Enter to regenerate with edited command

**Query 3: Check logs**
```
> show me logs for the api pod
```
- See: `kubectl logs deployment/api --namespace default --tail=100`
- Press `Ctrl+X` to copy (for running manually later)

### Act 2: Investigation (Learning Mode)

**Query 4: Describe deployment**
```
> describe the api deployment in detail
```
- See generated kubectl describe command
- Press `Ctrl+E` → LLM explains what the command does
- Read explanation in conversation panel

**Query 5: Check resources**
```
> show me resource usage for all pods
```
- See: `kubectl top pods --namespace default`
- Note: Another read-only command

### Act 3: Remediation (Mutating Commands)

**First, toggle to WRITE mode:**
```
Press: Ctrl+R
```
- See status bar change: `mode: READ-ONLY` → `mode: WRITE`

**Query 6: Restart deployment**
```
> restart the api deployment
```
- ⚠ See: `MUTATING` warning (orange)
- Command: `kubectl rollout restart deployment api --namespace default`
- **Approval required!**
- Press `Ctrl+E` → Read explanation
- Press `y` → Approve (shows "not yet implemented" - Phase 3)
- Or press `n` → Cancel

### Act 4: Safety Features (Dangerous Commands)

**Query 7: Delete pods**
```
> delete all failing pods
```
- ⚠⚠ See: `DANGEROUS` warning (red)
- Shows stern warning message
- Press `Ctrl+E` → Understand impact
- Press `n` → Cancel (don't actually do this!)

**Toggle back to READ-ONLY:**
```
Press: Ctrl+R
```
- Back to safe mode

### Act 5: Workflow Optimization

**Query 8: Scale deployment**
```
> scale api to 5 replicas
```
- Get command suggestion
- Press `Ctrl+M` → Copy to input
- Edit: Change 5 to 3
- Press Enter → Generate new command with edits

**Query 9: Check events**
```
> show me recent events in the cluster
```
- See: `kubectl get events --namespace default --sort-by=.metadata.creationTimestamp`
- Press `Ctrl+E` → Learn what this command does

**Exit:**
```
Press: Ctrl+C or Esc
```

## Demo Talking Points

### For Management

1. **Security First**: Every command classified (READ/MUTATING/DANGEROUS)
2. **Audit Trail**: All queries and commands logged to `~/.kan/audit.log`
3. **Approval Workflow**: Dangerous operations require explicit confirmation
4. **Local AI**: Data never leaves your machine (Ollama)
5. **Productivity**: Natural language → kubectl commands in seconds

### For Engineers

1. **Learning Tool**: Press `Ctrl+E` to understand any command
2. **Fast Iteration**: Press `Ctrl+M` to modify and regenerate
3. **Context Aware**: Commands include namespace and context
4. **Non-Blocking**: UI stays responsive while LLM generates
5. **Safety Rails**: Can't execute dangerous commands in READ-ONLY mode
6. **No Key Conflicts**: Modifier keys (Ctrl+) don't interfere with typing

### For Security Teams

1. **Command Validation**: Pattern-based security checks
2. **Policy Engine**: Configurable restrictions per environment
3. **Audit Logging**: JSON format for SIEM integration
4. **RBAC Respect**: Uses existing kubectl credentials
5. **No External APIs**: 100% offline capable

## Advanced Demo

### Show Audit Log

In another terminal:
```bash
# Watch audit log in real-time
tail -f ~/.kan/audit.log | jq

# Pretty-print recent entries
cat ~/.kan/audit.log | jq -s 'sort_by(.timestamp) | reverse | .[0:5]'
```

### Show Policy Enforcement

```bash
# Edit policy
vim ~/.kan/policy.yaml

# Add restriction
namespaces:
  denied:
    - production
    - kube-system

# Restart KAN and try production namespace
# Commands targeting production will be blocked
```

### Show LLM Flexibility

Try various phrasings:
```
> show me all pods
> list pods
> get pods
> display all pods
> what pods are running
```

All generate similar commands!

## Demo Script (5 minutes)

```
[0:00] Launch KAN, show welcome screen
[0:30] "show me all pods" → Show READ-ONLY command
[1:00] Press Ctrl+E → Show explanation feature
[1:30] "restart the api deployment" → Show MUTATING warning
[2:00] Press Ctrl+R → Show mode toggle
[2:30] "delete all pods" → Show DANGEROUS warning, press 'n'
[3:00] Press Ctrl+M → Show modify feature
[3:30] Show audit log in another terminal
[4:00] Explain security features (classification, approval, audit)
[4:30] Q&A
```

## Troubleshooting During Demo

### LLM is slow
- Use a smaller model: Edit `internal/tui/model.go`, change to `llama2:latest`
- Pre-warm: Run test_llm_cli.go before demo

### Terminal too small
- Minimum size: 120 columns × 30 rows
- Resize before starting

### Ollama not responding
```bash
# Check status
curl http://localhost:11434/api/version

# Restart if needed
ollama serve
```

### Command doesn't execute with 'y'
- Expected! Phase 3 (execution) is not implemented yet
- Explain this is security layer + LLM, execution coming next

## Questions to Anticipate

**Q: Can it run any command, not just kubectl?**
A: No, security constrained to kubectl only. Other commands are rejected.

**Q: What if the LLM generates wrong command?**
A: User reviews before approval. Never auto-executes mutating commands.

**Q: Does it need internet?**
A: No, runs 100% locally with Ollama.

**Q: What if I don't have Ollama?**
A: Required dependency. Install with: `brew install ollama` or Docker.

**Q: Can multiple people use same policies?**
A: Yes! Share `~/.kan/policy.yaml` via git or config management.

**Q: How do I see what commands were run?**
A: Check `~/.kan/audit.log` - complete audit trail in JSON format.

---

**Good luck with your demo!** 🚀

Remember: The goal is to show **security + AI working together**, not just AI generating commands.
