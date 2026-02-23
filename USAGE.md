# ChaosLite Usage Guide

This guide provides detailed usage instructions for ChaosLite, organized by user persona and use case.

---

## Table of Contents

1. [Basic Usage](#basic-usage)
2. [Experiment Types](#experiment-types)
3. [Presets](#presets)
4. [Advanced Options](#advanced-options)
5. [Configuration](#configuration)
6. [Common Use Cases](#common-use-cases)
7. [Troubleshooting](#troubleshooting)

---

## Basic Usage

### Listing Available Experiments

```bash
./chaoslite list
```

Output:
```
=== Chaos Experiments ===
  cpu               Stress CPU (0-100%)
  memory            Consume memory (1-80%)
  disk              Generate disk I/O
  network-latency   Add latency (1-10000ms)
  network-loss      Packet loss (0-100%)
  process-stress    Stress process by name
  process-kill     Kill process (DISABLED)

=== Incident Scenarios ===
  database-down    Simulate DB failure
  high-load        Traffic spike
  memory-leak      Memory leak
  slow-response   Slow API
  service-crash   Crash

=== Presets ===
  --preset light   (10%, 10s)
  --preset medium  (50%, 30s)
  --preset heavy  (80%, 60s)
```

### Running an Experiment

```bash
# Basic syntax
echo "y" | ./chaoslite run <experiment> [flags]

# Example: CPU stress test
echo "y" | ./chaoslite run cpu --duration 30 --load 80
```

---

## Experiment Types

### 1. CPU Stress (`cpu`)

Simulates CPU load using multiple goroutines.

```bash
# 50% CPU load for 30 seconds
echo "y" | ./chaoslite run cpu --duration 30 --load 50

# Maximum safe load (90%)
echo "y" | ./chaoslite run cpu --duration 10 --load 90
```

**Parameters:**
- `--load` (1-100): Percentage of CPU to stress

### 2. Memory Stress (`memory`)

Allocates and holds memory for testing.

```bash
# 50% of available memory for 30 seconds
echo "y" | ./chaoslite run memory --duration 30 --load 50

# Conservative test
echo "y" | ./chaoslite run memory --duration 10 --load 20
```

**Parameters:**
- `--load` (1-80): Percentage of memory to allocate

**Note:** Memory is capped at 500MB maximum for safety.

### 3. Disk I/O (`disk`)

Generates disk read/write operations.

```bash
# Run disk I/O stress for 30 seconds
echo "y" | ./chaoslite run disk --duration 30
```

**Parameters:**
- No additional parameters (uses 100% of disk capacity)

### 4. Network Latency (`network-latency`)

Adds network delay to packets.

```bash
# Add 100ms latency
echo "y" | ./chaoslite run network-latency --duration 30 --load 100

# Add 500ms latency
echo "y" | ./chaoslite run network-latency --duration 30 --load 500
```

**Parameters:**
- `--load` (1-10000): Latency in milliseconds

**Note:** Requires root (`sudo`) for real network chaos. Falls back to simulation without root.

### 5. Packet Loss (`network-loss`)

Simulates network packet loss.

```bash
# 10% packet loss
echo "y" | ./chaoslite run network-loss --duration 30 --load 10

# 50% packet loss
echo "y" | ./chaoslite run network-loss --duration 30 --load 50
```

**Parameters:**
- `--load` (0-100): Percentage of packets to drop

**Note:** Requires root (`sudo`) for real network chaos.

### 6. Process Stress (`process-stress`)

Monitors processes by name.

```bash
# Monitor nginx processes
echo "y" | ./chaoslite run process-stress --target nginx --duration 60

# Monitor all bash processes
echo "y" | ./chaoslite run process-stress --target bash --duration 30
```

**Parameters:**
- `--target`: Process name to find and monitor

---

## Presets

Presets provide quick configurations for common scenarios.

| Preset | Load | Duration | Best For |
|--------|------|----------|----------|
| light | 10% | 10s | Quick sanity checks |
| medium | 50% | 30s | Standard testing |
| heavy | 80% | 60s | Stress testing |

### Using Presets

```bash
# Use preset (load and duration)
echo "y" | ./chaoslite run cpu --preset heavy

# Override preset duration
echo "y" | ./chaoslite run cpu --preset heavy --duration 30

# Override preset load
echo "y" | ./chaoslite run cpu --preset medium --load 70
```

**Note:** Explicit flags override preset values only for duration (if different from default).

---

## Advanced Options

### Dry Run

Preview what an experiment will do without executing:

```bash
./chaoslite run cpu --dry-run --duration 30 --load 80
# Output: [DRY RUN] Would run cpu for 30s with load 80%
```

### JSON Output

Get machine-readable output for monitoring:

```bash
./chaoslite run cpu --json --duration 3 --load 50
# Output:
# {
#   "experiment": "cpu",
#   "success": true,
#   "duration_seconds": 3.001
# }
```

### Quiet Mode

Minimal output:

```bash
echo "y" | ./chaoslite run cpu --quiet --duration 3 --load 50
```

### Network Interface

Specify network interface for network chaos:

```bash
# Use eth1 instead of default eth0
echo "y" | ./chaoslite run network-latency --interface eth1 --duration 30 --load 100
```

---

## Configuration

### Default Configuration Location

ChaosLite looks for config in: `~/.chaoslite/config.yaml`

### Example Configuration

```yaml
safety:
  # Whitelist of allowed experiments (empty = all allowed)
  allowed_experiments:
    - cpu
    - memory
    - disk
    - network-latency
    - network-loss
    - process-stress
  
  # Maximum duration in seconds
  max_duration: 300
  
  # Auto-revert changes
  auto_revert: true
  
  # Require confirmation before running
  require_confirmation: true

logging:
  level: info
  output: stdout

defaults:
  duration: 60
  load_percent: 50
  network_latency: 100
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `CHAOSLITE_SAFETY_MAX_DURATION` | Override max duration |
| `CHAOSLITE_LOG_LEVEL` | Override log level |

---

## Common Use Cases

### 1. Local Development Testing

```bash
# Quick test before deployment
echo "y" | ./chaoslite run cpu --preset light --duration 10
```

### 2. CI/CD Integration

```bash
# In CI pipeline
chaoslite run cpu --json --duration 30 --load 50 > test-results.json
```

### 3. Load Testing

```bash
# Simulate production load
echo "y" | ./chaoslite run cpu --preset heavy
echo "y" | ./chaoslite run memory --load 50 --duration 60
```

### 4. Network Testing

```bash
# Test with network latency
sudo chaoslite run network-latency --duration 60 --load 200

# Test with packet loss
sudo chaoslite run network-loss --duration 60 --load 10
```

### 5. Process Monitoring

```bash
# Find resource-intensive processes
echo "y" | ./chaoslite run process-stress --target node --duration 30
```

---

## Troubleshooting

### "experiment not allowed" Error

Your config whitelist may be restricting experiments:

```bash
# Check your config
cat ~/.chaoslite/config.yaml
```

### "need root privileges" Warning

Network experiments require root for real chaos:

```bash
# Run with sudo
sudo ./chaoslite run network-latency --duration 30 --load 100

# Or run without sudo for simulation mode
./chaoslite run network-latency --duration 30 --load 100
```

### "process not found" Error

Process targeting requires an existing process:

```bash
# Find running processes
ps aux | grep <process-name>

# Try with common processes
./chaoslite run process-stress --target bash --dry-run
```

### "duration exceeds max" Error

Reduce duration or increase max in config:

```yaml
safety:
  max_duration: 600  # 10 minutes
```

---

## Getting Help

```bash
# Show help
./chaoslite --help
./chaoslite run --help
./chaoslite simulate --help

# Show version
./chaoslite version
```

---

## Next Steps

- Read the [Persona Guide](PERSONA.md) to find your use case
- Check out [Advanced Configuration](CONFIG.md)
- Join our [Discussions](https://github.com/chinna250801/chaoslite/discussions)
