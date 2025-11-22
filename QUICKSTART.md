# TraceLess Quick Start Guide

Get started with TraceLess in 5 minutes.

## 1️⃣ Build TraceLess

```bash
# Navigate to traceless directory
cd traceless

# Build for your platform
go build -o traceless

# Or use the Makefile
make build
```

## 2️⃣ Set Authorization

**REQUIRED:** Acknowledge you have permission to scan the system:

```bash
export TRACELESS_AUTHORIZED=yes
```

Add to your `~/.bashrc` or `~/.zshrc` for persistent authorization.

## 3️⃣ Run Your First Scan

```bash
# Scan all processes
./traceless

# Verbose mode
./traceless -v

# Scan specific PID
./traceless -pid 1234

# JSON output
./traceless -json > report.json
```

## 4️⃣ Understand the Output

### Clean System
```
✅ No exposures detected! System appears secure.
```

### Exposures Found
```
🔴 Severity: CRITICAL
📦 Process:  node (PID: 12345)
🔍 Type:     ENVIRONMENT_VARIABLE
📋 Issue:    Database password exposed in environment variable

💡 Remediation:
   Use secure secret management (Vault, AWS Secrets Manager, etc.)
   Never pass secrets via environment variables in production
```

## 5️⃣ Fix Exposures

### Common Fixes

#### Environment Variable Exposures
❌ **Bad:**
```bash
export DB_PASSWORD=mysecret
node app.js
```

✅ **Good:**
```bash
# Use a secrets manager
# Or at minimum, use a secure config file with restricted permissions
chmod 600 config.json
node app.js
```

#### Command Line Exposures
❌ **Bad:**
```bash
psql postgresql://user:password@localhost/db
```

✅ **Good:**
```bash
# Use .pgpass file or connection service file
psql postgresql://localhost/db
```

#### Privilege Issues
❌ **Bad:**
```bash
sudo node app.js  # Running as root unnecessarily
```

✅ **Good:**
```bash
# Create dedicated user
sudo useradd -r -s /bin/false appuser
sudo -u appuser node app.js
```

## 6️⃣ Integrate into CI/CD

### GitHub Actions Example

```yaml
name: Security Scan

on: [push, pull_request]

jobs:
  traceless-scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Download TraceLess
        run: |
          wget https://github.com/yourorg/traceless/releases/download/v1.0.0/traceless-linux-amd64
          chmod +x traceless-linux-amd64

      - name: Run Scan
        env:
          TRACELESS_AUTHORIZED: yes
        run: |
          ./traceless-linux-amd64 -json > scan-results.json

      - name: Upload Results
        uses: actions/upload-artifact@v3
        with:
          name: security-scan
          path: scan-results.json
```

### GitLab CI Example

```yaml
security-scan:
  stage: test
  image: golang:1.21
  script:
    - go build -o traceless
    - export TRACELESS_AUTHORIZED=yes
    - ./traceless -json > scan-results.json
  artifacts:
    reports:
      junit: scan-results.json
    paths:
      - scan-results.json
```

## 7️⃣ Advanced Usage

### Scan Docker Containers

```bash
# Get container PID
CONTAINER_PID=$(docker inspect -f '{{.State.Pid}}' container_name)

# Scan container processes
./traceless -pid $CONTAINER_PID
```

### Schedule Regular Scans

```bash
# Add to crontab
crontab -e

# Run every 6 hours
0 */6 * * * TRACELESS_AUTHORIZED=yes /usr/local/bin/traceless -json >> /var/log/traceless.log 2>&1
```

### Parse JSON Output

```bash
# Count critical findings
./traceless -json | jq '[.findings[] | select(.severity=="CRITICAL")] | length'

# List all exposed secrets
./traceless -json | jq '.findings[] | {pid: .pid, process: .process_name, issue: .description}'

# Filter by process name
./traceless -json | jq '.findings[] | select(.process_name=="node")'
```

## 8️⃣ Troubleshooting

### "Permission denied" errors

**Problem:** Cannot read some `/proc` entries

**Solution:**
```bash
# Run with sudo for full system scan
sudo TRACELESS_AUTHORIZED=yes ./traceless
```

### No exposures found but you know secrets exist

**Problem:** Secrets might be in different format

**Solution:**
- Check `patterns.go` and add custom patterns
- Use verbose mode: `./traceless -v`
- Manually inspect suspicious processes

### False positives

**Problem:** Tool reports test/development secrets

**Solution:**
- This is actually good! Shows what an attacker would see
- Fix these in dev too - practice secure habits
- Consider separate patterns for dev/prod

## 9️⃣ Best Practices

### For Development
1. Run TraceLess before committing code
2. Use `.env` files (gitignored) for local development
3. Never commit secrets to version control
4. Use mock/dummy values in tests

### For Production
1. Use dedicated secrets management (Vault, AWS Secrets Manager)
2. Rotate credentials regularly
3. Implement least-privilege access
4. Monitor for new exposures continuously

### For Security Teams
1. Integrate into security baseline scans
2. Include in penetration testing methodology
3. Use as part of incident response (check for credential exposure)
4. Train developers on common exposure patterns

## 🎓 Learning Resources

- [OWASP Secrets Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html)
- [CIS Benchmark for Linux](https://www.cisecurity.org/benchmark/linux)
- [NIST Guidelines on Access Control](https://csrc.nist.gov/publications/detail/sp/800-53/rev-5/final)

## 💬 Getting Help

- Check the main README.md for detailed documentation
- Review common exposure patterns in `patterns.go`
- Open an issue on GitHub for bugs or feature requests

---

**You're now ready to use TraceLess! Start scanning and secure your systems.** 🚀
