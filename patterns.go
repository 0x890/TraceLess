package main

import (
	"regexp"
	"strings"
)

type SecretPattern struct {
	Name        string
	Description string
	Severity    string
	KeyPattern  *regexp.Regexp
	ValueCheck  func(string) bool
}

type CommandPattern struct {
	Name        string
	Description string
	Severity    string
	Pattern     *regexp.Regexp
}

var envSecretPatterns = []SecretPattern{
	// Database Credentials
	{
		Name:        "DATABASE_PASSWORD",
		Description: "Database password exposed in environment variable",
		Severity:    "CRITICAL",
		KeyPattern:  regexp.MustCompile(`(?i)(DB|DATABASE|MYSQL|POSTGRES|POSTGRESQL|MONGO|MONGODB|REDIS).*PASS(WORD)?`),
		ValueCheck:  isNonEmpty,
	},
	{
		Name:        "DATABASE_URL",
		Description: "Database connection string with embedded credentials",
		Severity:    "CRITICAL",
		KeyPattern:  regexp.MustCompile(`(?i)(DB|DATABASE).*URL`),
		ValueCheck:  containsCredentials,
	},

	// AWS Credentials
	{
		Name:        "AWS_SECRET_KEY",
		Description: "AWS secret access key exposed",
		Severity:    "CRITICAL",
		KeyPattern:  regexp.MustCompile(`(?i)AWS.*(SECRET|ACCESS).*KEY`),
		ValueCheck:  isNonEmpty,
	},
	{
		Name:        "AWS_SESSION_TOKEN",
		Description: "AWS session token exposed",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)AWS.*SESSION.*TOKEN`),
		ValueCheck:  isNonEmpty,
	},

	// Cloud Provider Credentials
	{
		Name:        "AZURE_CREDENTIALS",
		Description: "Azure credentials exposed",
		Severity:    "CRITICAL",
		KeyPattern:  regexp.MustCompile(`(?i)AZURE.*(SECRET|PASSWORD|KEY|CREDENTIAL)`),
		ValueCheck:  isNonEmpty,
	},
	{
		Name:        "GCP_CREDENTIALS",
		Description: "GCP credentials exposed",
		Severity:    "CRITICAL",
		KeyPattern:  regexp.MustCompile(`(?i)(GOOGLE|GCP|GCLOUD).*(SECRET|KEY|CREDENTIAL|AUTH)`),
		ValueCheck:  isNonEmpty,
	},

	// API Keys and Tokens
	{
		Name:        "API_KEY",
		Description: "API key exposed in environment variable",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)API.*KEY`),
		ValueCheck:  isNonEmpty,
	},
	{
		Name:        "API_SECRET",
		Description: "API secret exposed in environment variable",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)API.*SECRET`),
		ValueCheck:  isNonEmpty,
	},
	{
		Name:        "ACCESS_TOKEN",
		Description: "Access token exposed in environment variable",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)ACCESS.*TOKEN`),
		ValueCheck:  isNonEmpty,
	},
	{
		Name:        "AUTH_TOKEN",
		Description: "Authentication token exposed",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)AUTH.*TOKEN`),
		ValueCheck:  isNonEmpty,
	},

	// Generic Secrets
	{
		Name:        "SECRET_KEY",
		Description: "Generic secret key exposed",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)SECRET.*KEY`),
		ValueCheck:  isNonEmpty,
	},
	{
		Name:        "PRIVATE_KEY",
		Description: "Private key exposed in environment variable",
		Severity:    "CRITICAL",
		KeyPattern:  regexp.MustCompile(`(?i)PRIVATE.*KEY`),
		ValueCheck:  isNonEmpty,
	},

	// JWT and Session Secrets
	{
		Name:        "JWT_SECRET",
		Description: "JWT signing secret exposed",
		Severity:    "CRITICAL",
		KeyPattern:  regexp.MustCompile(`(?i)JWT.*(SECRET|KEY|SIGN)`),
		ValueCheck:  isNonEmpty,
	},
	{
		Name:        "SESSION_SECRET",
		Description: "Session secret exposed",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)SESSION.*(SECRET|KEY)`),
		ValueCheck:  isNonEmpty,
	},

	// Email/SMTP Credentials
	{
		Name:        "SMTP_PASSWORD",
		Description: "SMTP password exposed",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)(SMTP|MAIL|EMAIL).*(PASS|PASSWORD)`),
		ValueCheck:  isNonEmpty,
	},

	// OAuth and Social Auth
	{
		Name:        "OAUTH_SECRET",
		Description: "OAuth client secret exposed",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)OAUTH.*(SECRET|CLIENT.*SECRET)`),
		ValueCheck:  isNonEmpty,
	},
	{
		Name:        "GITHUB_TOKEN",
		Description: "GitHub personal access token exposed",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)GITHUB.*(TOKEN|PAT|KEY)`),
		ValueCheck:  isNonEmpty,
	},

	// Encryption Keys
	{
		Name:        "ENCRYPTION_KEY",
		Description: "Encryption key exposed",
		Severity:    "CRITICAL",
		KeyPattern:  regexp.MustCompile(`(?i)ENCRYPT.*KEY`),
		ValueCheck:  isNonEmpty,
	},

	// Generic Password
	{
		Name:        "PASSWORD",
		Description: "Password exposed in environment variable",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)(^PASSWORD$|.*_PASSWORD$|.*_PASS$)`),
		ValueCheck:  isNonEmpty,
	},

	// Service-specific
	{
		Name:        "SLACK_TOKEN",
		Description: "Slack token exposed",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)SLACK.*(TOKEN|WEBHOOK|KEY)`),
		ValueCheck:  isNonEmpty,
	},
	{
		Name:        "STRIPE_KEY",
		Description: "Stripe secret key exposed",
		Severity:    "CRITICAL",
		KeyPattern:  regexp.MustCompile(`(?i)STRIPE.*(SECRET|KEY)`),
		ValueCheck:  isNonEmpty,
	},
	{
		Name:        "TWILIO_AUTH",
		Description: "Twilio auth token exposed",
		Severity:    "HIGH",
		KeyPattern:  regexp.MustCompile(`(?i)TWILIO.*(AUTH|TOKEN|SECRET)`),
		ValueCheck:  isNonEmpty,
	},
}

var commandLinePatterns = []CommandPattern{
	// Database connection strings
	{
		Name:        "POSTGRESQL_CONNECTION",
		Description: "PostgreSQL connection string with credentials in command line",
		Severity:    "CRITICAL",
		Pattern:     regexp.MustCompile(`postgres(ql)?://[^:]+:[^@]+@`),
	},
	{
		Name:        "MYSQL_CONNECTION",
		Description: "MySQL connection string with credentials in command line",
		Severity:    "CRITICAL",
		Pattern:     regexp.MustCompile(`mysql://[^:]+:[^@]+@`),
	},
	{
		Name:        "MONGODB_CONNECTION",
		Description: "MongoDB connection string with credentials in command line",
		Severity:    "CRITICAL",
		Pattern:     regexp.MustCompile(`mongodb(\+srv)?://[^:]+:[^@]+@`),
	},

	// Command line passwords
	{
		Name:        "PASSWORD_ARG",
		Description: "Password passed as command line argument",
		Severity:    "CRITICAL",
		// Exclude -p followed by paths, numbers (ports), or common false positives
		// Only match --password or --pass (long form) to reduce false positives
		Pattern: regexp.MustCompile(`(?i)(--password|--pass)\s+\S+`),
	},

	// Authorization headers
	{
		Name:        "BEARER_TOKEN",
		Description: "Bearer token in command line (e.g., curl with Authorization header)",
		Severity:    "HIGH",
		Pattern:     regexp.MustCompile(`(?i)Authorization:\s*Bearer\s+\S+`),
	},
	{
		Name:        "BASIC_AUTH",
		Description: "Basic authentication in command line",
		Severity:    "HIGH",
		Pattern:     regexp.MustCompile(`(?i)Authorization:\s*Basic\s+\S+`),
	},

	// API keys in URLs
	{
		Name:        "API_KEY_URL",
		Description: "API key embedded in URL",
		Severity:    "HIGH",
		Pattern:     regexp.MustCompile(`(?i)[?&](api[-_]?key|apikey|key)=\S+`),
	},
	{
		Name:        "ACCESS_TOKEN_URL",
		Description: "Access token embedded in URL",
		Severity:    "HIGH",
		Pattern:     regexp.MustCompile(`(?i)[?&](access[-_]?token|token)=\S+`),
	},

	// SSH/SCP with passwords
	{
		Name:        "SSH_PASSWORD",
		Description: "SSH/SCP command with password argument",
		Severity:    "HIGH",
		Pattern:     regexp.MustCompile(`(?i)(ssh|scp|sftp).*(-p|password)\s+\S+`),
	},

	// Docker with secrets
	{
		Name:        "DOCKER_SECRET",
		Description: "Docker command with exposed secrets",
		Severity:    "HIGH",
		Pattern:     regexp.MustCompile(`(?i)docker.*(--env|e)\s+\w*(SECRET|PASSWORD|KEY|TOKEN)\w*=\S+`),
	},

	// Git with credentials
	{
		Name:        "GIT_CREDENTIALS",
		Description: "Git command with embedded credentials",
		Severity:    "CRITICAL",
		Pattern:     regexp.MustCompile(`git\s+(clone|pull|push|fetch).*https?://[^:]+:[^@]+@`),
	},

	// AWS CLI with secrets
	{
		Name:        "AWS_CLI_SECRET",
		Description: "AWS CLI command with secret key",
		Severity:    "CRITICAL",
		Pattern:     regexp.MustCompile(`(?i)aws.*--secret(-access)?-key\s+\S+`),
	},
}

func matchSecretPattern(key, value string) (*SecretPattern, bool) {
	for i := range envSecretPatterns {
		pattern := &envSecretPatterns[i]

		if pattern.KeyPattern.MatchString(key) {
			if pattern.ValueCheck(value) {
				return pattern, true
			}
		}
	}

	return nil, false
}

func matchCommandLinePattern(cmdline string) (*CommandPattern, bool) {
	for i := range commandLinePatterns {
		pattern := &commandLinePatterns[i]

		if pattern.Pattern.MatchString(cmdline) {
			return pattern, true
		}
	}

	return nil, false
}

// Value check functions

func isNonEmpty(value string) bool {
	return len(strings.TrimSpace(value)) > 0
}

func containsCredentials(value string) bool {
	// Check if the value looks like a connection string with credentials
	return strings.Contains(value, "://") && strings.Contains(value, ":") && strings.Contains(value, "@")
}
