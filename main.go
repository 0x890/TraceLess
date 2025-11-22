package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
)

const (
	version = "1.0.0"
	banner  = `
╔════════════════════════════════════════════════════════════════╗
║                        TraceLess v%s                        ║
║          Real-Time Process Exposure Detection Tool            ║
╚════════════════════════════════════════════════════════════════╝

⚠️  AUTHORIZATION REQUIRED ⚠️
This tool is for AUTHORIZED security testing only:
  ✓ Security auditing of YOUR OWN systems
  ✓ Authorized penetration testing engagements
  ✓ DevSecOps security hardening
  ✓ Educational/research purposes with permission

Unauthorized access to computer systems is illegal.
`
)

var (
	verbose    bool
	jsonOutput bool
	pidFilter  int
)

func init() {
	flag.BoolVar(&verbose, "v", false, "Verbose output")
	flag.BoolVar(&jsonOutput, "json", false, "Output in JSON format")
	flag.IntVar(&pidFilter, "pid", 0, "Scan specific PID only")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, banner, version)
		fmt.Fprintf(os.Stderr, "\nUsage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}
}

func main() {
	flag.Parse()

	fmt.Fprintf(os.Stderr, banner, version)

	// Platform check
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		fmt.Fprintf(os.Stderr, "\n❌ TraceLess currently supports Linux and Windows only\n")
		os.Exit(1)
	}

	// Consent check
	if os.Getenv("TRACELESS_AUTHORIZED") != "yes" {
		fmt.Fprintf(os.Stderr, "\n⚠️  You must acknowledge authorization by setting:\n")
		fmt.Fprintf(os.Stderr, "   export TRACELESS_AUTHORIZED=yes\n\n")
		fmt.Fprintf(os.Stderr, "This confirms you have permission to scan this system.\n")
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "\n🔍 Starting process exposure scan...\n\n")

	scanner := NewScanner(verbose)
	findings, err := scanner.Scan(pidFilter)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Scan failed: %v\n", err)
		os.Exit(1)
	}

	// Output results
	if jsonOutput {
		outputJSON(findings)
	} else {
		outputText(findings)
	}

	// Summary
	if !jsonOutput {
		printSummary(findings)
	}

	// Exit code based on findings
	if len(findings) > 0 {
		os.Exit(1)
	}
}

func printSummary(findings []Finding) {
	fmt.Fprintf(os.Stderr, "\n╔════════════════════════════════════════════════════════════════╗\n")
	fmt.Fprintf(os.Stderr, "║                         SCAN SUMMARY                           ║\n")
	fmt.Fprintf(os.Stderr, "╚════════════════════════════════════════════════════════════════╝\n\n")

	criticalCount := 0
	highCount := 0
	mediumCount := 0
	lowCount := 0

	for _, f := range findings {
		switch f.Severity {
		case "CRITICAL":
			criticalCount++
		case "HIGH":
			highCount++
		case "MEDIUM":
			mediumCount++
		case "LOW":
			lowCount++
		}
	}

	if len(findings) == 0 {
		fmt.Fprintf(os.Stderr, "✅ No exposures detected! System appears secure.\n\n")
		return
	}

	fmt.Fprintf(os.Stderr, "Total Exposures Found: %d\n\n", len(findings))
	if criticalCount > 0 {
		fmt.Fprintf(os.Stderr, "  🔴 CRITICAL: %d\n", criticalCount)
	}
	if highCount > 0 {
		fmt.Fprintf(os.Stderr, "  🟠 HIGH:     %d\n", highCount)
	}
	if mediumCount > 0 {
		fmt.Fprintf(os.Stderr, "  🟡 MEDIUM:   %d\n", mediumCount)
	}
	if lowCount > 0 {
		fmt.Fprintf(os.Stderr, "  🔵 LOW:      %d\n", lowCount)
	}
	fmt.Fprintf(os.Stderr, "\n⚠️  Remediation Required: Review and fix exposures above.\n\n")
}
