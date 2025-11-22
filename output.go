package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

func outputText(findings []Finding) {
	if len(findings) == 0 {
		return
	}

	// Sort by severity
	sortedFindings := sortBySeverity(findings)

	for i, finding := range sortedFindings {
		printFinding(i+1, finding)
	}
}

func outputJSON(findings []Finding) {
	output := struct {
		Findings []Finding `json:"findings"`
		Count    int       `json:"count"`
	}{
		Findings: findings,
		Count:    len(findings),
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	encoder.Encode(output)
}

func printFinding(num int, f Finding) {
	severityIcon := getSeverityIcon(f.Severity)
	severityColor := getSeverityColor(f.Severity)

	fmt.Fprintf(os.Stderr, "╔════════════════════════════════════════════════════════════════╗\n")
	fmt.Fprintf(os.Stderr, "║ EXPOSURE #%-3d                                                 ║\n", num)
	fmt.Fprintf(os.Stderr, "╚════════════════════════════════════════════════════════════════╝\n\n")

	fmt.Fprintf(os.Stderr, "%s Severity: %s%s%s\n", severityIcon, severityColor, f.Severity, colorReset)
	fmt.Fprintf(os.Stderr, "📦 Process:  %s (PID: %d)\n", f.ProcessName, f.PID)
	fmt.Fprintf(os.Stderr, "🔍 Type:     %s\n", f.Type)
	fmt.Fprintf(os.Stderr, "📋 Issue:    %s\n\n", f.Description)

	if f.Value != "" {
		fmt.Fprintf(os.Stderr, "💾 Value:    %s\n", f.Value)
	}

	fmt.Fprintf(os.Stderr, "🔬 Evidence:\n")
	fmt.Fprintf(os.Stderr, "   %s\n", f.Evidence)

	// Remediation advice
	fmt.Fprintf(os.Stderr, "\n💡 Remediation:\n")
	fmt.Fprintf(os.Stderr, "   %s\n", getRemediation(f.Type))

	fmt.Fprintf(os.Stderr, "\n")
}

func getSeverityIcon(severity string) string {
	switch severity {
	case "CRITICAL":
		return "🔴"
	case "HIGH":
		return "🟠"
	case "MEDIUM":
		return "🟡"
	case "LOW":
		return "🔵"
	default:
		return "⚪"
	}
}

const (
	colorRed    = "\033[1;31m"
	colorOrange = "\033[1;33m"
	colorYellow = "\033[1;33m"
	colorBlue   = "\033[1;34m"
	colorReset  = "\033[0m"
)

func getSeverityColor(severity string) string {
	switch severity {
	case "CRITICAL":
		return colorRed
	case "HIGH":
		return colorOrange
	case "MEDIUM":
		return colorYellow
	case "LOW":
		return colorBlue
	default:
		return ""
	}
}

func getRemediation(findingType string) string {
	switch findingType {
	case "ENVIRONMENT_VARIABLE":
		return "Use secure secret management (Vault, AWS Secrets Manager, etc.)\n" +
			"   Never pass secrets via environment variables in production"

	case "COMMAND_LINE":
		return "Never pass credentials via command line arguments\n" +
			"   Use configuration files with restricted permissions or stdin"

	case "PRIVILEGE_ESCALATION":
		return "Run process with minimum required privileges\n" +
			"   Use a dedicated service account instead of root"

	case "NETWORK_EXPOSURE":
		return "Bind to specific interfaces (127.0.0.1) instead of 0.0.0.0\n" +
			"   Use firewalls to restrict access if binding to all interfaces is required"

	default:
		return "Review security best practices for this exposure type"
	}
}

func sortBySeverity(findings []Finding) []Finding {
	sorted := make([]Finding, len(findings))
	copy(sorted, findings)

	severityOrder := map[string]int{
		"CRITICAL": 0,
		"HIGH":     1,
		"MEDIUM":   2,
		"LOW":      3,
	}

	sort.Slice(sorted, func(i, j int) bool {
		return severityOrder[sorted[i].Severity] < severityOrder[sorted[j].Severity]
	})

	return sorted
}
