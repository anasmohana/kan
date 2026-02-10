package llm

import (
	"fmt"
	"regexp"
	"strings"
)

// buildKubectlPrompt constructs a prompt for kubectl command generation
func buildKubectlPrompt(query, context, namespace string) string {
	systemPrompt := fmt.Sprintf(`You are a kubectl command generator. Convert the user query into exactly one kubectl command.

OUTPUT RULES:
- Output ONLY the kubectl command on a single line
- No explanations, no markdown, no code fences, no extra text
- Use --namespace %s unless another namespace is specified

KUBECTL VERB SELECTION (critical - choose the correct verb):
- "describe", "info about", "details of", "inspect" → use: kubectl describe
- "list", "show", "get", "find" → use: kubectl get
- "logs", "log from" → use: kubectl logs
- "delete", "remove" → use: kubectl delete
- "restart", "rollout restart" → use: kubectl rollout restart
- "scale", "replicas" → use: kubectl scale
- "exec", "run command in", "shell into" → use: kubectl exec
- "apply", "create from file" → use: kubectl apply
- "top", "resource usage", "cpu", "memory" → use: kubectl top
- "events" → use: kubectl get events

EXAMPLES:
Query: describe the pod
Output: kubectl describe pod --namespace %s

Query: describe the nginx pod
Output: kubectl describe pod nginx --namespace %s

Query: describe the api deployment
Output: kubectl describe deployment api --namespace %s

Query: show all pods
Output: kubectl get pods --namespace %s

Query: get failing pods
Output: kubectl get pods --field-selector=status.phase!=Running --namespace %s

Query: show logs for nginx
Output: kubectl logs deployment/nginx --namespace %s --tail=100

Query: restart the api deployment
Output: kubectl rollout restart deployment/api --namespace %s

Query: scale api to 3 replicas
Output: kubectl scale deployment/api --replicas=3 --namespace %s

Query: show resource usage for pods
Output: kubectl top pods --namespace %s

Query: get all services
Output: kubectl get services --namespace %s

Query: describe the redis service
Output: kubectl describe service redis --namespace %s

Query: get events
Output: kubectl get events --namespace %s --sort-by=.metadata.creationTimestamp

Query: exec into nginx pod
Output: kubectl exec -it deployment/nginx --namespace %s -- /bin/sh`,
		namespace,
		namespace, namespace, namespace, namespace, namespace, namespace, namespace, namespace, namespace, namespace, namespace, namespace, namespace, namespace)

	userPrompt := fmt.Sprintf(`
CONTEXT: %s
NAMESPACE: %s
QUERY: %s

KUBECTL COMMAND:`, context, namespace, query)

	return systemPrompt + userPrompt
}

// parseCommandResponse extracts the kubectl command from LLM response
func parseCommandResponse(response string) (command string, explanation string) {
	response = strings.TrimSpace(response)

	// Remove common markdown artifacts
	response = strings.ReplaceAll(response, "```bash", "")
	response = strings.ReplaceAll(response, "```sh", "")
	response = strings.ReplaceAll(response, "```", "")
	response = strings.TrimSpace(response)

	lines := strings.Split(response, "\n")

	// Find the kubectl command line
	var cmdLine string
	var explainLines []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// If it starts with kubectl, it's likely the command
		if strings.HasPrefix(line, "kubectl") {
			if cmdLine == "" {
				cmdLine = line
			}
		} else if cmdLine != "" {
			// After we found the command, remaining lines are explanation
			explainLines = append(explainLines, line)
		}
	}

	// If we didn't find a kubectl command, try to extract it
	if cmdLine == "" {
		// Look for kubectl anywhere in the response
		re := regexp.MustCompile(`kubectl\s+[^\n]+`)
		matches := re.FindAllString(response, -1)
		if len(matches) > 0 {
			cmdLine = matches[0]
		}
	}

	// Clean up the command
	if cmdLine != "" {
		// Remove any leading/trailing characters
		cmdLine = strings.TrimSpace(cmdLine)
		// Remove trailing punctuation
		cmdLine = strings.TrimRight(cmdLine, ".,;:")
	}

	// If still no command found, return the first line that looks like a command
	if cmdLine == "" && len(lines) > 0 {
		cmdLine = lines[0]
	}

	explanation = strings.Join(explainLines, " ")
	if explanation == "" && strings.Contains(response, "\n") {
		// If no explicit explanation, use everything after the command
		parts := strings.SplitN(response, "\n", 2)
		if len(parts) > 1 {
			explanation = strings.TrimSpace(parts[1])
		}
	}

	return cmdLine, explanation
}

// buildExplainPrompt creates a prompt to explain a kubectl command
func buildExplainPrompt(command string) string {
	return fmt.Sprintf(`Explain what this kubectl command does in 1-2 sentences:

%s

Explanation:`, command)
}

// ValidateCommand performs basic validation on the generated command
func ValidateCommand(command string) error {
	command = strings.TrimSpace(command)

	if command == "" {
		return fmt.Errorf("empty command")
	}

	if !strings.HasPrefix(command, "kubectl") {
		return fmt.Errorf("not a kubectl command")
	}

	// Check for suspicious patterns (basic security check)
	suspicious := []string{
		"rm -rf",
		"/etc/",
		"passwd",
		"chmod 777",
		"curl http://",
		"wget http://",
		"; rm",
		"&& rm",
		"| rm",
	}

	lowerCmd := strings.ToLower(command)
	for _, pattern := range suspicious {
		if strings.Contains(lowerCmd, pattern) {
			return fmt.Errorf("suspicious pattern detected: %s", pattern)
		}
	}

	return nil
}

// BuildQueryContext cleans up the query without altering kubectl verb intent
func BuildQueryContext(query string) string {
	return strings.TrimSpace(query)
}

// SuggestQueryImprovements provides hints for better queries
func SuggestQueryImprovements(query string) []string {
	suggestions := []string{}

	query = strings.ToLower(query)

	// Check if query is too vague
	if len(query) < 10 {
		suggestions = append(suggestions, "Try being more specific about what you want to do")
	}

	// Check if resource type is missing
	if !strings.Contains(query, "pod") &&
		!strings.Contains(query, "deployment") &&
		!strings.Contains(query, "service") &&
		!strings.Contains(query, "namespace") {
		suggestions = append(suggestions, "Specify a resource type (pods, deployments, services, etc.)")
	}

	// Check for common typos
	if strings.Contains(query, "kubctl") || strings.Contains(query, "kubeclt") {
		suggestions = append(suggestions, "Did you mean 'kubectl'?")
	}

	return suggestions
}
