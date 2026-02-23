# ChaosLite Persona Guide

This guide helps you find the right ChaosLite usage pattern based on your role and use case.

---

## Table of Contents

1. [Personas Overview](#personas-overview)
2. [Developer](#developer)
3. [QA Engineer](#qa-engineer)
4. [SRE/DevOps](#sredevops)
5. [Security Engineer](#security-engineer)
6. [Team Lead/Manager](#team-leadmanager)

---

## Personas Overview

| Persona | Primary Goal | Recommended Experiments |
|---------|--------------|----------------------|
| **Developer** | Test code resilience | CPU, Memory, Process-stress |
| **QA Engineer** | Validate system behavior | All experiments, Scenarios |
| **SRE/DevOps** | Production readiness | Network, Disk, Full stress |
| **Security Engineer** | Find vulnerabilities | Network chaos, Resource exhaustion |
| **Team Lead** | Team-wide standards | Dry-run, JSON output |

---

## Developer

### Profile

- Writes application code
- Tests locally before committing
- Needs quick, safe experiments
- Focuses on code-level resilience

### Recommended Experiments

```bash
# Quick CPU test before commit
echo "y" | chaoslite run cpu --preset light

# Test memory handling
echo "y" | chaoslite run memory --load 30 --duration 10

# Monitor your application process
echo "y" | chaoslite run process-stress --target myapp --duration 30
```

### Key Features

- **Dry-run**: Preview experiments before running
- **Light Preset**: Quick sanity checks
- **Process Targeting**: Monitor specific apps

### Typical Workflow

```bash
# 1. List available experiments
chaoslite list

# 2. Test locally with dry-run first
chaoslite run cpu --dry-run --duration 5 --load 50

# 3. Run actual test
echo "y" | chaoslite run cpu --duration 5 --load 50

# 4. Check application logs
```

### Pro Tips

- Use `--dry-run` to verify parameters
- Use `--quiet` in scripts
- Process stress works great with `target node` for Node.js apps

---

## QA Engineer

### Profile

- Validates system behavior
- Creates test scenarios
- Reports bugs to developers
- Needs reproducible tests

### Recommended Experiments

```bash
# Full system stress test
echo "y" | chaoslite run cpu --preset heavy
echo "y" | chaoslite run memory --load 50 --duration 60

# Network resilience
chaoslite simulate slow-response --duration 10

# Test failure handling
chaoslite simulate database-down --duration 5
```

### Key Features

- **Presets**: Standard test configurations
- **Scenarios**: Pre-built incident simulations
- **JSON Output**: Machine-readable results

### Typical Workflow

```bash
# 1. Run baseline test
chaoslite run cpu --json --duration 30 --load 50 > results/baseline.json

# 2. Run with network chaos
chaoslite run network-latency --json --duration 30 --load 100 > results/network-test.json

# 3. Compare results
diff results/baseline.json results/network-test.json
```

### Pro Tips

- Use `--json` for automated testing
- Combine multiple experiments for comprehensive tests
- Save JSON output for regression testing

---

## SRE/DevOps

### Profile

- Ensures production readiness
- Creates runbooks
- Tests incident response
- Needs realistic chaos scenarios

### Recommended Experiments

```bash
# Full production-like load test
sudo chaoslite run network-latency --duration 120 --load 200
sudo chaoslite run network-loss --duration 60 --load 5

# Disk I/O stress
chaoslite run disk --duration 60

# Test monitoring alerts
chaoslite run memory --load 60 --duration 30
```

### Key Features

- **Real Network Chaos**: Uses `tc` for actual network manipulation
- **Long Duration**: Test sustained load
- **Multiple Experiments**: Combine for realistic scenarios

### Typical Workflow

```bash
# 1. Check current system state
uptime
free -h
df -h

# 2. Run production readiness test
echo "y" | sudo chaoslite run network-latency --duration 60 --load 500

# 3. Verify monitoring captures it
# Check Prometheus/Datadog/Grafana alerts

# 4. Test incident response
chaoslite stop network-latency

# 5. Document findings
```

### Pro Tips

- Use `sudo` for real network chaos
- Test during maintenance windows
- Coordinate with team before running

---

## Security Engineer

### Profile

- Finds vulnerabilities
- Tests edge cases
- Validates security controls
- Needs targeted attack simulation

### Recommended Experiments

```bash
# Resource exhaustion test
chaoslite run memory --load 80 --duration 30
chaoslite run cpu --load 90 --duration 30

# Network-based attacks
sudo chaoslite run network-loss --duration 10 --load 50

# Test rate limiting
chaoslite run network-latency --load 1000 --duration 5
```

### Key Features

- **High Load**: Push systems to breaking point
- **Network Chaos**: Test DDoS resilience
- **Process Targeting**: Find vulnerable processes

### Typical Workflow

```bash
# 1. Enumerate processes
ps aux | head -20

# 2. Find targetable processes
chaoslite run process-stress --target nginx --dry-run

# 3. Run resource exhaustion
echo "y" | chaoslite run memory --load 70 --duration 30

# 4. Check for:
# - Memory leaks
# - Failed health checks
# - Authentication timeouts
# - Rate limit bypasses
```

### Pro Tips

- Document all vulnerabilities found
- Test both authenticated and unauthenticated scenarios
- Combine with penetration testing tools

---

## Team Lead/Manager

### Profile

- Sets team standards
- Reviews test results
- Reports to stakeholders
- Needs overview, not details

### Recommended Usage

```bash
# View team testing status
chaoslite list

# Review test results (JSON)
chaoslite run cpu --json --duration 30 --load 50 > reports/cpu-test.json

# Generate summary
cat reports/cpu-test.json | jq '{experiment, success, duration_seconds}'
```

### Key Features

- **JSON Output**: Parseable results
- **Dry-run**: Safe demonstrations
- **List Command**: Overview of capabilities

### Typical Workflow

```bash
# 1. Show team's chaos testing capability
chaoslite list
chaoslite version

# 2. Review latest test results
cat reports/latest-test.json

# 3. Create presentation
# Use chaoslite list output to show features

# 4. Set team standards
# Create config.yaml with team-approved experiments
```

### Pro Tips

- Use JSON output for dashboards
- Create team-wide config files
- Schedule regular chaos testing reviews

---

## Quick Reference by Goal

### I want to...

| Goal | Command |
|------|---------|
| **Quick test** | `chaoslite run cpu --preset light` |
| **Stress test** | `chaoslite run cpu --preset heavy` |
| **Memory test** | `chaoslite run memory --load 50` |
| **Network test** | `sudo chaoslite run network-latency --load 100` |
| **Process test** | `chaoslite run process-stress --target myapp` |
| **Safe preview** | `chaoslite run cpu --dry-run` |
| **CI/CD** | `chaoslite run cpu --json --duration 30` |
| **Demo** | `chaoslite list` then `chaoslite run cpu --dry-run` |

---

## Common Patterns

### Pattern 1: Pre-Deployment Testing

```bash
# Developer runs before every deploy
echo "y" | chaoslite run cpu --preset medium
echo "y" | chaoslite run memory --load 30
```

### Pattern 2: Nightly CI Tests

```bash
# Automated nightly tests
chaoslite run cpu --json --duration 60 > results/cpu.json
chaoslite run memory --json --duration 60 > results/memory.json
```

### Pattern 3: Weekly Game Days

```bash
# SRE team coordinates
# Morning: CPU + Memory stress
# Afternoon: Network chaos
# Evening: Recovery validation
```

### Pattern 4: Incident Response Training

```bash
# Simulate production issue
chaoslite simulate database-down
chaoslite run network-latency --load 500

# Team practices response
# Document learnings
```

---

## Next Steps

1. **Identify your persona** - Use the section above
2. **Start small** - Use `--dry-run` and light presets
3. **Scale up** - Increase duration and load over time
4. **Automate** - Use JSON output in CI/CD
5. **Share results** - Document findings with team

---

## Need Help?

- 📖 Full docs: [USAGE.md](USAGE.md)
- 🐛 Issues: [GitHub Issues](https://github.com/chinna250801/chaoslite/issues)
- 💬 Questions: [Discussions](https://github.com/chinna250801/chaoslite/discussions)
