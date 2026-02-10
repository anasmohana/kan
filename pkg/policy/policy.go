package policy

import (
	"fmt"
	"regexp"
	"strings"
)

// SecurityMode defines the overall security posture
type SecurityMode string

const (
	SecurityModeStrict      SecurityMode = "strict"
	SecurityModeNormal      SecurityMode = "normal"
	SecurityModePermissive  SecurityMode = "permissive"
)

// Policy represents security policies for command execution
type Policy struct {
	// Security mode
	Mode SecurityMode

	// Audit settings
	AuditEnabled    bool
	AuditLogPath    string

	// Approval requirements
	RequireApproval bool
	DryRunDefault   bool

	// Kubernetes restrictions
	AllowedContexts   []string
	AllowedNamespaces []string
	DeniedNamespaces  []string

	// Command restrictions
	DeniedOperations []string
	AllowedOperations []string

	// Custom rules
	CustomDenyPatterns  []string
	CustomAllowPatterns []string
}

// DefaultPolicy returns a secure default policy
func DefaultPolicy() *Policy {
	return &Policy{
		Mode:            SecurityModeStrict,
		AuditEnabled:    true,
		AuditLogPath:    "", // Will use default
		RequireApproval: true,
		DryRunDefault:   true,
		AllowedContexts: []string{}, // Empty = all allowed
		AllowedNamespaces: []string{}, // Empty = all allowed
		DeniedNamespaces: []string{"kube-system", "kube-public", "kube-node-lease"},
		DeniedOperations: []string{
			"delete",
			"drain",
			"cordon",
			"taint",
		},
		AllowedOperations:   []string{},
		CustomDenyPatterns:  []string{},
		CustomAllowPatterns: []string{},
	}
}

// PermissivePolicy returns a permissive policy for development
func PermissivePolicy() *Policy {
	return &Policy{
		Mode:                SecurityModePermissive,
		AuditEnabled:        true,
		AuditLogPath:        "",
		RequireApproval:     false,
		DryRunDefault:       false,
		AllowedContexts:     []string{},
		AllowedNamespaces:   []string{},
		DeniedNamespaces:    []string{},
		DeniedOperations:    []string{},
		AllowedOperations:   []string{},
		CustomDenyPatterns:  []string{},
		CustomAllowPatterns: []string{},
	}
}

// ValidationResult holds policy validation results
type PolicyValidationResult struct {
	Allowed      bool
	Reason       string
	Violations   []string
	Suggestions  []string
}

// ValidateCommand checks if a command is allowed by policy
func (p *Policy) ValidateCommand(command, context, namespace string) PolicyValidationResult {
	result := PolicyValidationResult{
		Allowed:    true,
		Violations: []string{},
		Suggestions: []string{},
	}

	command = strings.TrimSpace(command)

	// In permissive mode, allow everything
	if p.Mode == SecurityModePermissive {
		return result
	}

	// Check context restrictions
	if len(p.AllowedContexts) > 0 && !contains(p.AllowedContexts, context) {
		result.Allowed = false
		result.Violations = append(result.Violations,
			fmt.Sprintf("Context '%s' is not in allowed list", context))
		result.Suggestions = append(result.Suggestions,
			fmt.Sprintf("Switch to one of: %s", strings.Join(p.AllowedContexts, ", ")))
	}

	// Check namespace restrictions
	if contains(p.DeniedNamespaces, namespace) {
		result.Allowed = false
		result.Violations = append(result.Violations,
			fmt.Sprintf("Namespace '%s' is explicitly denied", namespace))
		result.Suggestions = append(result.Suggestions,
			"Use a different namespace")
	}

	if len(p.AllowedNamespaces) > 0 && !contains(p.AllowedNamespaces, namespace) {
		result.Allowed = false
		result.Violations = append(result.Violations,
			fmt.Sprintf("Namespace '%s' is not in allowed list", namespace))
		result.Suggestions = append(result.Suggestions,
			fmt.Sprintf("Switch to one of: %s", strings.Join(p.AllowedNamespaces, ", ")))
	}

	// Check denied operations
	for _, op := range p.DeniedOperations {
		if strings.Contains(strings.ToLower(command), strings.ToLower(op)) {
			result.Allowed = false
			result.Violations = append(result.Violations,
				fmt.Sprintf("Operation '%s' is denied by policy", op))
		}
	}

	// Check allowed operations (if specified, only these are allowed)
	if len(p.AllowedOperations) > 0 {
		found := false
		for _, op := range p.AllowedOperations {
			if strings.Contains(strings.ToLower(command), strings.ToLower(op)) {
				found = true
				break
			}
		}
		if !found {
			result.Allowed = false
			result.Violations = append(result.Violations,
				"Operation not in allowed list")
			result.Suggestions = append(result.Suggestions,
				fmt.Sprintf("Only these operations are allowed: %s",
					strings.Join(p.AllowedOperations, ", ")))
		}
	}

	// Check custom deny patterns
	for _, pattern := range p.CustomDenyPatterns {
		if matched, _ := regexp.MatchString(pattern, command); matched {
			result.Allowed = false
			result.Violations = append(result.Violations,
				fmt.Sprintf("Command matches denied pattern: %s", pattern))
		}
	}

	// Check custom allow patterns (override denials if pattern matches)
	if !result.Allowed {
		for _, pattern := range p.CustomAllowPatterns {
			if matched, _ := regexp.MatchString(pattern, command); matched {
				result.Allowed = true
				result.Violations = []string{}
				result.Reason = "Allowed by custom pattern override"
				break
			}
		}
	}

	if !result.Allowed && len(result.Violations) > 0 {
		result.Reason = strings.Join(result.Violations, "; ")
	}

	return result
}

// IsContextAllowed checks if a kubectl context is allowed
func (p *Policy) IsContextAllowed(context string) bool {
	if len(p.AllowedContexts) == 0 {
		return true // Empty list means all allowed
	}
	return contains(p.AllowedContexts, context)
}

// IsNamespaceAllowed checks if a namespace is allowed
func (p *Policy) IsNamespaceAllowed(namespace string) bool {
	// Check denied first
	if contains(p.DeniedNamespaces, namespace) {
		return false
	}

	// If allowed list is empty, allow all (except denied)
	if len(p.AllowedNamespaces) == 0 {
		return true
	}

	return contains(p.AllowedNamespaces, namespace)
}

// ShouldRequireApproval checks if approval is required
func (p *Policy) ShouldRequireApproval() bool {
	if p.Mode == SecurityModePermissive {
		return false
	}
	return p.RequireApproval
}

// ShouldUseDryRun checks if dry-run should be default
func (p *Policy) ShouldUseDryRun() bool {
	if p.Mode == SecurityModePermissive {
		return false
	}
	return p.DryRunDefault
}

// Helper function
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if strings.EqualFold(s, item) {
			return true
		}
	}
	return false
}

// Merge combines two policies (p takes precedence)
func (p *Policy) Merge(other *Policy) *Policy {
	merged := *p

	// Merge allowed contexts
	merged.AllowedContexts = uniqueStrings(
		append(p.AllowedContexts, other.AllowedContexts...))

	// Merge allowed namespaces
	merged.AllowedNamespaces = uniqueStrings(
		append(p.AllowedNamespaces, other.AllowedNamespaces...))

	// Merge denied namespaces
	merged.DeniedNamespaces = uniqueStrings(
		append(p.DeniedNamespaces, other.DeniedNamespaces...))

	return &merged
}

func uniqueStrings(slice []string) []string {
	seen := make(map[string]bool)
	result := []string{}

	for _, item := range slice {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}

	return result
}
