# ChaosLite

<p align="center">
  <img src="https://img.shields.io/badge/Version-0.2.0-blue?style=for-the-badge&logo=go" alt="Version">
  <img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" alt="License">
  <img src="https://img.shields.io/badge/Platform-Linux-lightgrey?style=for-the-badge&logo=linux" alt="Platform">
  <img src="https://img.shields.io/badge/Go-1.23+-00ADD8?style=for-the-badge&logo=go" alt="Go">
</p>

<p align="center">
  A <strong>developer-friendly chaos engineering CLI tool</strong> for testing application resilience locally. Safe, simple, and free forever.
</p>

---

## Why ChaosLite?

In production, failures are inevitable. **ChaosLite** helps you proactively find weaknesses before they cause outages by introducing controlled chaos into your local development and testing environments.

### Key Benefits

- 🛡️ **Safe by Default** - Whitelists, duration limits, and confirmation prompts prevent accidents
- 🚀 **Zero Dependencies** - Single binary, no agents or Kubernetes required
- 💰 **Free Forever** - No subscriptions, no hidden costs
- ⚡ **Fast Installation** - Download and run in seconds
- 🔧 **Developer-Friendly** - Presets, JSON output, and dry-run mode

---

## Features

| Feature | Description |
|---------|-------------|
| **CPU Stress** | Real CPU load simulation using goroutines |
| **Memory Stress** | Memory allocation and consumption testing |
| **Disk I/O** | Generate disk read/write stress |
| **Network Latency** | Add network delay (uses `tc` when root) |
| **Packet Loss** | Simulate network packet loss |
| **Process Targeting** | Find and monitor processes by name |
| **Presets** | Light (10%/10s), Medium (50%/30s), Heavy (80%/60s) |
| **JSON Output** | Machine-readable results for monitoring |
| **Incident Scenarios** | Simulate database failures, traffic spikes, etc. |

---

## Installation

### Quick Install (Recommended)

```bash
# Download the latest release
curl -sL https://github.com/chinna250801/chaoslite/releases/latest/download/chaoslite-linux-amd64 -o chaoslite

# Make executable
chmod +x chaoslite

# Move to PATH
sudo mv chaoslite /usr/local/bin/chaoslite
```

### Build from Source

```bash
# Clone repository
git clone https://github.com/chinna250801/chaoslite.git
cd chaoslite

# Build
go build -o chaoslite ./cmd/chaoslite

# Run
./chaoslite --help
```

---

## Quick Start

```bash
# List all available experiments
chaoslite list

# Run a simple CPU stress test (3 seconds)
echo "y" | chaoslite run cpu --duration 3 --load 50

# Run with preset
echo "y" | chaoslite run cpu --preset heavy

# Dry run (preview without executing)
chaoslite run cpu --dry-run --duration 5 --load 80

# Target a specific process
echo "y" | chaoslite run process-stress --target nginx --duration 10

# JSON output for monitoring
chaoslite run cpu --json --duration 3 | jq .

# Run incident simulation
chaoslite simulate database-down --duration 5
```

---

## Commands

### `chaoslite run <experiment>`

Run a chaos experiment.

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--duration` | `-d` | Duration in seconds | 60 |
| `--load` | `-l` | Load/value (1-100) | 50 |
| `--target` | - | Target process name | - |
| `--interface` | - | Network interface | eth0 |
| `--preset` | - | Preset: light, medium, heavy | - |
| `--dry-run` | - | Preview without executing | false |
| `--quiet` | `-q` | Minimal output | false |
| `--json` | - | JSON output | false |

### `chaoslite simulate <scenario>`

Run an incident simulation scenario.

```bash
chaoslite simulate database-down
chaoslite simulate high-load
chaoslite simulate memory-leak
chaoslite simulate slow-response
chaoslite simulate service-crash
```

### Other Commands

| Command | Description |
|---------|-------------|
| `chaoslite list` | List all experiments and scenarios |
| `chaoslite status` | Show running experiments |
| `chaoslite stop <name>` | Stop a running experiment |
| `chaoslite version` | Show version information |

---

## Examples

### CPU Stress Test

```bash
# Basic CPU stress
echo "y" | chaoslite run cpu --duration 30 --load 80

# With JSON output
chaoslite run cpu --json --duration 10 --load 50
# Output:
# {
#   "experiment": "cpu",
#   "success": true,
#   "duration_seconds": 10.002
# }
```

### Memory Stress Test

```bash
# Allocate 50% of available memory
echo "y" | chaoslite run memory --duration 30 --load 50
```

### Network Latency

```bash
# Add 100ms latency (requires root for real tc)
sudo chaoslite run network-latency --duration 30 --load 100

# Without root, runs in simulation mode
chaoslite run network-latency --duration 10 --load 200
```

### Process Monitoring

```bash
# Find and monitor nginx processes
echo "y" | chaoslite run process-stress --target nginx --duration 60
```

---

## Configuration

ChaosLite looks for config in `~/.chaoslite/config.yaml`.

### Example Configuration

```yaml
# Safety settings
safety:
  # Whitelist of allowed experiments
  allowed_experiments:
    - cpu
    - memory
    - disk
    - network-latency
    - network-loss
    - process-stress
  
  # Maximum duration (seconds)
  max_duration: 300
  
  # Auto-revert on completion
  auto_revert: true
  
  # Require confirmation
  require_confirmation: true

# Logging
logging:
  level: info
  output: stdout

# Defaults
defaults:
  duration: 60
  load_percent: 50
  network_latency: 100
```

---

## Safety Features

1. **Whitelist** - Only allow specific experiments
2. **Max Duration** - Prevent runaway experiments
3. **Confirmation** - Confirm before running
4. **Process Kill Disabled** - Can't accidentally kill processes
5. **Dry Run** - Preview experiments before running

---

## Performance

| Experiment | Performance |
|------------|-------------|
| CPU (80%, 3s) | ~5x parallelization across cores |
| Memory | Up to 500MB allocation |
| Disk I/O | ~10 writes/second |
| Binary Size | ~8MB |

---

## Comparison with Other Tools

| Feature | ChaosLite | Gremlin | Chaos Mesh | Litmus |
|---------|-----------|---------|------------|--------|
| Type | CLI | SaaS | K8s Native | K8s Native |
| Installation | Binary | Agent | Helm | Operator |
| Cost | Free | $99+/mo | Free | Free |
| Binary Size | ~8MB | ~50MB | ~100MB | ~200MB |
| Process Targeting | ✅ | ❌ | ❌ | ❌ |
| Presets | ✅ | ✅ | ❌ | ❌ |

---

## Roadmap

- [ ] Windows/macOS support
- [ ] SSH-based remote execution
- [ ] Web dashboard
- [ ] Experiment scheduling
- [ ]更多 network chaos types (DNS, HTTP)

---

## License

MIT License - See [LICENSE](LICENSE) for details.

---

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

---

## Support

- 📖 [Documentation](docs/)
- 🐛 [Issue Tracker](https://github.com/chinna250801/chaoslite/issues)
- 💬 [Discussions](https://github.com/chinna250801/chaoslite/discussions)

---

<p align="center">
  Made with ❤️ by <a href="https://github.com/chinna250801">chinna250801</a>
</p>
