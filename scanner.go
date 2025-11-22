package main

import (
	"bufio"
	"fmt"
	"io/ioutil"
	"os"
	"strconv"
	"strings"
)

type Scanner struct {
	verbose bool
}

type Finding struct {
	PID         int    `json:"pid"`
	ProcessName string `json:"process_name"`
	Type        string `json:"type"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
	Value       string `json:"value,omitempty"`
	Evidence    string `json:"evidence"`
}

func NewScanner(verbose bool) *Scanner {
	return &Scanner{verbose: verbose}
}

func (s *Scanner) Scan(pidFilter int) ([]Finding, error) {
	var findings []Finding

	pids, err := s.enumerateProcesses()
	if err != nil {
		return nil, fmt.Errorf("failed to enumerate processes: %w", err)
	}

	if s.verbose {
		fmt.Fprintf(os.Stderr, "📊 Found %d running processes\n", len(pids))
	}

	for _, pid := range pids {
		// Filter by PID if specified
		if pidFilter > 0 && pid != pidFilter {
			continue
		}

		procFindings := s.scanProcess(pid)
		findings = append(findings, procFindings...)
	}

	return findings, nil
}

func (s *Scanner) enumerateProcesses() ([]int, error) {
	var pids []int

	// Linux: read /proc
	entries, err := ioutil.ReadDir("/proc")
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		// Check if directory name is a number (PID)
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}

		pids = append(pids, pid)
	}

	return pids, nil
}

func (s *Scanner) scanProcess(pid int) []Finding {
	var findings []Finding

	procName := s.getProcessName(pid)
	if procName == "" {
		return findings
	}

	// Scan environment variables
	envFindings := s.scanEnvironment(pid, procName)
	findings = append(findings, envFindings...)

	// Scan command line
	cmdFindings := s.scanCommandLine(pid, procName)
	findings = append(findings, cmdFindings...)

	// Check privileges
	privFindings := s.checkPrivileges(pid, procName)
	findings = append(findings, privFindings...)

	// Check status
	statusFindings := s.checkStatus(pid, procName)
	findings = append(findings, statusFindings...)

	return findings
}

func (s *Scanner) getProcessName(pid int) string {
	// Try to read comm first (process name)
	commPath := fmt.Sprintf("/proc/%d/comm", pid)
	data, err := ioutil.ReadFile(commPath)
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(data))
}

func (s *Scanner) scanEnvironment(pid int, procName string) []Finding {
	var findings []Finding

	envPath := fmt.Sprintf("/proc/%d/environ", pid)
	data, err := ioutil.ReadFile(envPath)
	if err != nil {
		// Process may have exited or we lack permissions
		return findings
	}

	// Environment variables are null-separated
	envVars := strings.Split(string(data), "\x00")

	for _, envVar := range envVars {
		if envVar == "" {
			continue
		}

		parts := strings.SplitN(envVar, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		// Check against secret patterns
		if pattern, matched := matchSecretPattern(key, value); matched {
			severity := pattern.Severity
			redactedValue := redactSecret(value)

			findings = append(findings, Finding{
				PID:         pid,
				ProcessName: procName,
				Type:        "ENVIRONMENT_VARIABLE",
				Severity:    severity,
				Description: pattern.Description,
				Value:       redactedValue,
				Evidence:    fmt.Sprintf("%s=%s", key, redactedValue),
			})
		}
	}

	return findings
}

func (s *Scanner) scanCommandLine(pid int, procName string) []Finding {
	var findings []Finding

	cmdlinePath := fmt.Sprintf("/proc/%d/cmdline", pid)
	data, err := ioutil.ReadFile(cmdlinePath)
	if err != nil {
		return findings
	}

	// Command line args are null-separated
	cmdline := strings.ReplaceAll(string(data), "\x00", " ")
	cmdline = strings.TrimSpace(cmdline)

	if cmdline == "" {
		return findings
	}

	// Check for secrets in command line
	if pattern, matched := matchCommandLinePattern(cmdline); matched {
		redactedCmd := redactSecret(cmdline)

		findings = append(findings, Finding{
			PID:         pid,
			ProcessName: procName,
			Type:        "COMMAND_LINE",
			Severity:    pattern.Severity,
			Description: pattern.Description,
			Evidence:    redactedCmd,
		})
	}

	return findings
}

func (s *Scanner) checkPrivileges(pid int, procName string) []Finding {
	var findings []Finding

	statusPath := fmt.Sprintf("/proc/%d/status", pid)
	file, err := os.Open(statusPath)
	if err != nil {
		return findings
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var uid, euid int

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "Uid:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				uid, _ = strconv.Atoi(fields[1])
				euid, _ = strconv.Atoi(fields[2])
			}
		}
	}

	// Check if running as root (UID 0)
	if uid == 0 || euid == 0 {
		// Skip system processes that legitimately need root
		if isSystemProcess(procName) {
			return findings
		}

		// Check if this is a process that typically shouldn't run as root
		if isUserProcess(procName) {
			findings = append(findings, Finding{
				PID:         pid,
				ProcessName: procName,
				Type:        "PRIVILEGE_ESCALATION",
				Severity:    "HIGH",
				Description: "Process running with root privileges unnecessarily",
				Evidence:    fmt.Sprintf("UID=%d EUID=%d", uid, euid),
			})
		}
	}

	return findings
}

func (s *Scanner) checkStatus(pid int, procName string) []Finding {
	var findings []Finding

	// Check network bindings
	tcpPath := fmt.Sprintf("/proc/%d/net/tcp", pid)
	if _, err := os.Stat(tcpPath); err == nil {
		// Process has network connections
		bindings := s.checkNetworkBindings(pid)
		for _, binding := range bindings {
			if binding == "0.0.0.0" || binding == "::" {
				findings = append(findings, Finding{
					PID:         pid,
					ProcessName: procName,
					Type:        "NETWORK_EXPOSURE",
					Severity:    "MEDIUM",
					Description: "Process binding to all interfaces (0.0.0.0)",
					Evidence:    fmt.Sprintf("Listening on %s", binding),
				})
			}
		}
	}

	return findings
}

func (s *Scanner) checkNetworkBindings(pid int) []string {
	var bindings []string

	// Read /proc/net/tcp to check for listening sockets
	netPath := "/proc/net/tcp"
	data, err := ioutil.ReadFile(netPath)
	if err != nil {
		return bindings
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.Contains(line, "0100007F") || strings.Contains(line, "00000000") {
			// Listening on localhost or all interfaces
			if strings.Contains(line, "00000000") {
				bindings = append(bindings, "0.0.0.0")
			}
		}
	}

	return bindings
}

func isSystemProcess(procName string) bool {
	// List of system processes that legitimately need root privileges
	systemProcesses := []string{
		// Init and system management
		"init", "systemd", "launchd", "upstart",

		// Container runtimes
		"dockerd", "containerd", "containerd-shim", "crio", "podman",

		// Network and RPC services
		"rpc.idmapd", "rpc.statd", "rpc.mountd", "rpcbind",
		"sshd", "dhclient", "dhcpcd", "networkmanager",

		// System daemons
		"udevd", "dbus-daemon", "systemd-", "cron", "crond",
		"rsyslogd", "syslogd", "journald",

		// Kernel processes
		"kthreadd", "ksoftirqd", "kworker", "migration",

		// Other legitimate system services
		"auditd", "polkitd", "acpid", "chronyd", "ntpd",
	}

	procLower := strings.ToLower(procName)
	for _, sp := range systemProcesses {
		if strings.Contains(procLower, sp) {
			return true
		}
	}

	return false
}

func isUserProcess(procName string) bool {
	// List of processes that commonly run as user and shouldn't need root
	userProcesses := []string{
		"node", "npm", "python", "python3", "ruby", "php",
		"java", "dotnet", "vim", "emacs",
		"code", "chrome", "firefox", "slack",
	}

	procLower := strings.ToLower(procName)
	for _, up := range userProcesses {
		if strings.Contains(procLower, up) {
			return true
		}
	}

	return false
}

func redactSecret(value string) string {
	if len(value) <= 8 {
		return "***REDACTED***"
	}

	// Show first 4 and last 4 characters
	return value[:4] + "***REDACTED***" + value[len(value)-4:]
}
