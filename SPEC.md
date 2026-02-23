# ChaosLite - Developer-Friendly Chaos Engineering

## 1. Project Overview

**Project Name:** ChaosLite  
**Type:** CLI Tool (Go)  
**Core Functionality:** Safe, simple chaos engineering for developers - run predefined chaos experiments and incident simulations locally without Kubernetes.

## 2. Problem Statement

Existing chaos engineering tools (Gremlin, LitmusChaos, Chaos Mesh) are:
- Enterprise-focused with complex setup
- Require Kubernetes
- Overkill for local development testing
- Lack developer-friendly UX

Developers need a simple tool to:
- Test resilience locally (laptop, Docker, VMs)
- Simulate incidents without cloud infrastructure
- Verify error handling in their applications

## 3. Target Users

- Backend developers testing error handling
- DevOps engineers validating deployment scripts
- SREs doing local chaos experiments
- Anyone wanting to test system resilience without cloud costs

## 4. Core Features

### 4.1 Chaos Experiments (Single Fault Injection)

| Experiment | Description | Safety |
|------------|-------------|--------|
| cpu-load | Stress CPU with configurable load | Max 90%, 60s limit |
| memory-stress | Consume memory | Max 80%, auto-revert |
| disk-io | Generate disk I/O | Limited to temp dirs |
| process-kill | Kill a process by name | Whitelist only |
| network-latency | Add latency to network | Configurable delay |
| network-loss | Packet loss simulation | Configurable % |
| dns-fail | Simulate DNS failure | Block DNS queries |

### 4.2 Incident Simulations (Multi-Fault)

| Scenario | Description |
|----------|-------------|
| database-down | DB becomes unreachable |
| high-load | Simulate traffic spike |
| service-timeout | External service timeouts |
| disk-full | Disk space exhaustion |
| memory-leak | Gradual memory consumption |

### 4.3 Safety Features

- **Whitelist Enforcement:** Only approved targets can be chaos'd
- **Auto-Revert:** All changes are automatically reverted on exit
- **Time Limits:** Max duration for any experiment (default: 60s)
- **Confirmation Prompt:** Required confirmation for destructive experiments
- **Dry-Run Mode:** Preview what would happen without executing

### 4.4 CLI Commands

```bash
chaoslite run <experiment> [flags]     # Run a chaos experiment
chaoslite simulate <scenario> [flags]  # Run an incident simulation
chaoslite list                          # List available experiments
chaoslite status                        # Show running experiments
chaoslite stop                          # Stop all running experiments
chaoslite logs                          # View experiment logs
```

## 5. Technical Architecture

### 5.1 Project Structure

```
chaoslite/
├── cmd/chaoslite/main.go       # Entry point
├── pkg/
│   ├── cli/commands.go         # CLI command handlers
│   ├── config/config.go        # Configuration management
│   ├── logger/logger.go       # Logging utilities
│   ├── engine/runner.go        # Chaos engine execution
│   ├── experiments/           # Individual experiment implementations
│   │   ├── cpu.go
│   │   ├── memory.go
│   │   ├── disk.go
│   │   ├── network.go
│   │   └── process.go
│   └── simulator/scenarios.go # Incident simulations
├── configs/
│   └── config.yaml            # Default configuration
└── go.mod
```

### 5.2 Dependencies

- **cobra**: CLI framework
- **viper**: Configuration management
- **gopsutil**: System metrics and process control
- **yaml.v3**: YAML parsing

## 6. Implementation Notes

### 6.1 Experiment Execution

Each experiment implements the `Experiment` interface:
```go
type Experiment interface {
    Name() string
    Description() string
    Validate(cfg *Config) error
    Run(cfg *Config, params map[string]interface{}) error
    Cleanup() error
}
```

### 6.2 Safety Implementation

- Use `stress-ng` if available, fallback to native Go
- Network chaos via `tc` (Linux) or native implementation
- All cleanup runs in deferred statements
- Context with timeout for all operations

### 6.3 Configuration

```yaml
# config.yaml
safety:
  max_duration_seconds: 60
  require_confirmation: true
  auto_revert: true
  whitelist:
    processes: ["nginx", "redis-server"]
    ports: [8080, 5432, 6379]

logging:
  level: info
  file: ./chaoslite.log

defaults:
  cpu_load: 50
  memory_percent: 50
  network_latency_ms: 100
```

## 7. Acceptance Criteria

- [ ] CLI installs via `go install`
- [ ] `chaoslite list` shows all experiments
- [ ] `chaoslite run cpu-load --duration 10s` executes successfully
- [ ] Experiment auto-reverts on completion
- [ ] Confirmation prompt appears for destructive experiments
- [ ] `chaoslite stop` halts running experiments
- [ ] Logs are written to configured file
- [ ] Whitelist prevents unauthorized targets
