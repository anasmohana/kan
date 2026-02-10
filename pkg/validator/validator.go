package validator

import (
	"regexp"
	"strings"
)

// CommandType represents the danger level of a kubectl command
type CommandType int

const (
	CommandTypeUnknown CommandType = iota
	CommandTypeReadOnly
	CommandTypeMutating
	CommandTypeDangerous
)

// ValidationResult holds the validation outcome
type ValidationResult struct {
	Type        CommandType
	IsAllowed   bool
	Warning     string
	Explanation string
	Suggestions []string
}

// Validator performs security validation on kubectl commands
type Validator struct {
	allowMutating  bool
	allowDangerous bool
}

// NewValidator creates a new validator with security settings
func NewValidator(allowMutating, allowDangerous bool) *Validator {
	return &Validator{
		allowMutating:  allowMutating,
		allowDangerous: allowDangerous,
	}
}

// Validate checks if a command is safe to execute
func (v *Validator) Validate(command string) ValidationResult {
	command = strings.TrimSpace(strings.ToLower(command))

	// Check if it's a kubectl command
	if !strings.HasPrefix(command, "kubectl") {
		return ValidationResult{
			Type:      CommandTypeUnknown,
			IsAllowed: false,
			Warning:   "Only kubectl commands are supported",
		}
	}

	// Classify the command
	cmdType := v.classifyCommand(command)

	result := ValidationResult{
		Type: cmdType,
	}

	switch cmdType {
	case CommandTypeReadOnly:
		result.IsAllowed = true
		result.Explanation = "This is a read-only operation that doesn't modify cluster state"

	case CommandTypeMutating:
		result.IsAllowed = v.allowMutating
		result.Warning = "This operation will modify cluster resources"
		result.Explanation = "Mutating operations can change the state of your cluster"
		if !result.IsAllowed {
			result.Suggestions = []string{
				"Switch to WRITE mode with Ctrl+R",
				"Use --dry-run flag to preview changes",
			}
		}

	case CommandTypeDangerous:
		result.IsAllowed = v.allowDangerous
		result.Warning = "DANGEROUS: This operation can cause data loss or service disruption"
		result.Explanation = "This command performs destructive operations that cannot be easily undone"
		if !result.IsAllowed {
			result.Suggestions = []string{
				"Switch to WRITE mode with Ctrl+R",
				"Consider backing up resources first",
				"Use label selectors to limit scope",
			}
		}

	default:
		result.IsAllowed = false
		result.Warning = "Unable to classify command safety"
	}

	return result
}

// classifyCommand determines the danger level of a kubectl command
func (v *Validator) classifyCommand(command string) CommandType {
	// Dangerous operations (destructive, hard to undo)
	dangerousPatterns := []string{
		`\bdelete\b.*\b--all\b`,           // delete --all
		`\bdelete\s+namespace\b`,          // delete namespace
		`\bdelete\s+pv\b`,                 // delete persistent volume
		`\bdelete\s+pvc\b`,                // delete persistent volume claim
		`\bdrain\b`,                       // drain node
		`\bcordon\b`,                      // cordon node
		`\btaint\b`,                       // taint node
		`\bdelete\s+(deployment|statefulset|daemonset)\b`, // delete workloads
		`\bdelete\s+.*\s+-n\s+kube-system\b`, // delete in kube-system
	}

	for _, pattern := range dangerousPatterns {
		if matched, _ := regexp.MatchString(pattern, command); matched {
			return CommandTypeDangerous
		}
	}

	// Mutating operations (modify state but less dangerous)
	mutatingPatterns := []string{
		`\bapply\b`,
		`\bcreate\b`,
		`\bdelete\b`,
		`\bpatch\b`,
		`\bedit\b`,
		`\bscale\b`,
		`\brollout\s+(restart|undo|pause|resume)\b`,
		`\bset\b`,
		`\blabel\b`,
		`\bannotate\b`,
		`\bexec\b`,
		`\bcp\b`,
		`\bport-forward\b`,
		`\bproxy\b`,
	}

	for _, pattern := range mutatingPatterns {
		if matched, _ := regexp.MatchString(pattern, command); matched {
			return CommandTypeMutating
		}
	}

	// Read-only operations (safe)
	readOnlyPatterns := []string{
		`\bget\b`,
		`\bdescribe\b`,
		`\blogs\b`,
		`\btop\b`,
		`\bapi-resources\b`,
		`\bapi-versions\b`,
		`\bcluster-info\b`,
		`\bconfig\s+view\b`,
		`\bversion\b`,
		`\bexplain\b`,
		`\bdiff\b`,
	}

	for _, pattern := range readOnlyPatterns {
		if matched, _ := regexp.MatchString(pattern, command); matched {
			return CommandTypeReadOnly
		}
	}

	return CommandTypeUnknown
}

// IsReadOnlyCommand is a quick check for read-only commands
func IsReadOnlyCommand(command string) bool {
	v := NewValidator(false, false)
	result := v.Validate(command)
	return result.Type == CommandTypeReadOnly
}

// RequiresApproval checks if a command needs explicit user approval
func RequiresApproval(command string) bool {
	v := NewValidator(false, false)
	result := v.Validate(command)
	return result.Type == CommandTypeMutating || result.Type == CommandTypeDangerous
}

// GetSafetyLevel returns a human-readable safety level
func GetSafetyLevel(cmdType CommandType) string {
	switch cmdType {
	case CommandTypeReadOnly:
		return "SAFE"
	case CommandTypeMutating:
		return "CAUTION"
	case CommandTypeDangerous:
		return "DANGER"
	default:
		return "UNKNOWN"
	}
}
