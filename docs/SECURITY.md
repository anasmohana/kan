# KAN Security Documentation

## Overview

KAN (Kubernetes AI Native) is designed with security as a first-class concern. This document outlines the security architecture, threat model, and best practices for safe deployment.

## Security Architecture

### Defense in Depth

KAN implements multiple layers of security:

```
┌──────────────────────────────────────┐
│   User Input Validation              │  Layer 1: Input sanitization
├──────────────────────────────────────┤
│   Policy Engine                      │  Layer 2: Policy-based restrictions
├──────────────────────────────────────┤
│   Command Validator                  │  Layer 3: Command classification
├──────────────────────────────────────┤
│   Approval Workflow                  │  Layer 4: Human-in-the-loop
├──────────────────────────────────────┤
│   Audit Logging                      │  Layer 5: Complete audit trail
├──────────────────────────────────────┤
│   RBAC Enforcement                   │  Layer 6: Kubernetes RBAC
└──────────────────────────────────────┘
```

## Key Security Features

### 1. Local LLM Processing

- **No Data Exfiltration**: All LLM processing happens locally via Ollama
- **Network Isolation**: No data sent to external APIs
- **Air-Gap Capable**: Can operate in completely offline environments
- **Compliance**: Meets strict data residency requirements

### 2. Command Classification

Commands are automatically classified into three categories:

| Type | Description | Example | Approval Required |
|------|-------------|---------|-------------------|
| **READ-ONLY** | Safe, read-only operations | `kubectl get pods` | No |
| **MUTATING** | State-changing operations | `kubectl scale deployment` | Yes |
| **DANGEROUS** | Destructive operations | `kubectl delete namespace` | Yes + Warning |

### 3. Approval Workflow

- **Visual Indicators**: Color-coded danger levels (green/orange/red)
- **Explicit Approval**: Mutating operations require explicit "y" confirmation
- **Cancellation**: Easy cancellation with "n" key
- **Dry-Run Preview**: See changes before applying

### 4. Audit Logging

All activities are logged in JSON format:

```json
{
  "timestamp": "2025-02-05T10:30:00Z",
  "event_type": "command_executed",
  "user": "devops-engineer",
  "query": "restart the api deployment",
  "command": "kubectl rollout restart deployment/api",
  "command_type": "mutating",
  "approved": true,
  "executed": true,
  "exit_code": 0,
  "context": "prod-cluster",
  "namespace": "production"
}
```

### 5. Policy Engine

Flexible, configurable policies:

- **Context Restrictions**: Limit to specific clusters
- **Namespace Restrictions**: Allow/deny specific namespaces
- **Operation Restrictions**: Block dangerous operations
- **Custom Rules**: Regex patterns for fine-grained control

## Threat Model

### Threats We Mitigate

| Threat | Mitigation |
|--------|-----------|
| **Accidental deletion** | Command classification + approval workflow |
| **Prompt injection** | Input sanitization + command validation |
| **Privilege escalation** | RBAC enforcement + policy engine |
| **Unauthorized access** | Audit logging + context restrictions |
| **Data exfiltration** | Local LLM only, no network calls |
| **Malicious commands** | Pattern-based denial rules |
| **Fat-finger errors** | Dry-run mode + explicit approval |

### Out of Scope

KAN does **not** protect against:

- Compromised user credentials (relies on kubectl auth)
- Malicious cluster administrators
- Physical access to the machine
- Social engineering attacks

## Security Modes

### Strict Mode (Default, Recommended for Production)

```yaml
mode: strict
approval:
  require_approval: true
  dry_run_default: true
operations:
  denied:
    - delete
    - drain
    - cordon
```

**Use When**: Production environments, shared clusters, compliance requirements

### Normal Mode (Balanced for Staging)

```yaml
mode: normal
approval:
  require_approval: true
  dry_run_default: true
operations:
  denied:
    - delete namespace
```

**Use When**: Staging environments, team development, testing

### Permissive Mode (Development Only)

```yaml
mode: permissive
approval:
  require_approval: false
  dry_run_default: false
```

**Use When**: Local development, personal learning, experimentation

⚠️ **Never use permissive mode in production**

## Best Practices

### For DevOps Teams

1. **Start with Strict Mode**: Begin with maximum security, relax as needed
2. **Review Audit Logs**: Regularly review `~/.kan/audit.log` for anomalies
3. **Context Separation**: Use different policies per environment (dev/staging/prod)
4. **Namespace Isolation**: Restrict access to sensitive namespaces (kube-system)
5. **Read-Only Default**: Use `kubectl config use-context` carefully

### For Security Teams

1. **Enable Audit Logging**: Always keep `audit.enabled: true`
2. **Centralize Logs**: Ship audit logs to SIEM/log aggregation
3. **Monitor Violations**: Alert on security_violation events
4. **Review Policies**: Periodically review and update policy.yaml
5. **Test Policies**: Validate policies don't break legitimate workflows

### For Compliance

KAN helps meet these compliance requirements:

- **SOC 2**: Audit logging, access controls, approval workflows
- **PCI-DSS**: Change management, audit trails, least privilege
- **HIPAA**: Access logging, authorization controls
- **ISO 27001**: Security controls, monitoring, incident response

## Incident Response

### If Unauthorized Command is Executed

1. **Check Audit Log**: `grep "command_executed" ~/.kan/audit.log`
2. **Identify User**: Review `user` field in audit events
3. **Review Command**: Check `command` and `command_type` fields
4. **Assess Impact**: Use `kubectl get events` to see cluster changes
5. **Rollback if Needed**: Use kubectl to revert changes
6. **Update Policy**: Add deny rules to prevent recurrence

### If Audit Log Shows Suspicious Activity

1. **Correlate Events**: Look for patterns (time, user, commands)
2. **Check Policy Violations**: Search for `security_violation` events
3. **Interview User**: Verify legitimate use vs. compromise
4. **Rotate Credentials**: If compromise suspected, rotate kubeconfig
5. **Update Access**: Revoke access if necessary

## Security Checklist

Before deploying KAN in your environment:

- [ ] Review and customize `~/.kan/policy.yaml`
- [ ] Enable audit logging
- [ ] Test policy with sample commands
- [ ] Configure context restrictions
- [ ] Set up log aggregation (if required)
- [ ] Train team on approval workflow
- [ ] Document escalation procedures
- [ ] Test incident response plan
- [ ] Review RBAC permissions
- [ ] Establish audit log review schedule

## Reporting Security Issues

If you discover a security vulnerability in KAN:

1. **Do NOT** open a public GitHub issue
2. Email security details to: [security contact - TBD]
3. Include:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

We will respond within 48 hours.

## Security Updates

Subscribe to security announcements:

- GitHub Watch → Custom → Security Alerts
- Check CHANGELOG.md for security fixes
- Review releases tagged with `security`

## Additional Resources

- [Kubernetes Security Best Practices](https://kubernetes.io/docs/concepts/security/)
- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [CIS Kubernetes Benchmark](https://www.cisecurity.org/benchmark/kubernetes)
- [NIST Cybersecurity Framework](https://www.nist.gov/cyberframework)

## Frequently Asked Questions

**Q: Is KAN safe for production use?**
A: Yes, when properly configured with strict mode and appropriate policies.

**Q: Can KAN execute commands without approval?**
A: Only read-only commands in normal/strict mode. Mutating commands always require approval in strict mode.

**Q: What data does KAN send to the internet?**
A: None. All LLM processing is local via Ollama.

**Q: How do I audit what commands were executed?**
A: Check `~/.kan/audit.log` for complete audit trail.

**Q: Can KAN bypass Kubernetes RBAC?**
A: No. KAN uses your kubectl credentials and respects RBAC.

**Q: What if the LLM generates a malicious command?**
A: Multiple layers prevent execution: classification, policy engine, approval workflow, and audit logging.

---

Last Updated: 2025-02-05
Version: 1.0.0
