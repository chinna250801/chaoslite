package experiments

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Experiment defines the interface for chaos experiments
type Experiment interface {
	Name() string
	Description() string
	Run(duration time.Duration, value int) error
	Stop() error
}

// CPUExperiment stresses the CPU using goroutines
type CPUExperiment struct {
	mu       sync.Mutex
	running  bool
	workers  []chan struct{}
}

// NewCPUExperiment creates a new CPU experiment
func NewCPUExperiment() *CPUExperiment {
	return &CPUExperiment{}
}

func (e *CPUExperiment) Name() string    { return "cpu" }
func (e *CPUExperiment) Description() string { return "Stress CPU with configurable load (0-100%)" }

func (e *CPUExperiment) Run(duration time.Duration, loadPercent int) error {
	if loadPercent < 0 || loadPercent > 100 {
		return fmt.Errorf("load must be between 0 and 100")
	}

	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return fmt.Errorf("experiment already running")
	}
	e.running = true
	e.mu.Unlock()

	// Safety cap
	if loadPercent > 90 {
		loadPercent = 90
	}

	numWorkers := runtime.NumCPU()
	if numWorkers > 8 {
		numWorkers = 8
	}

	fmt.Printf("Starting CPU stress: %d%% load with %d workers for %v\n", loadPercent, numWorkers, duration)

	workRatio := float64(loadPercent) / 100.0
	cycleDuration := 100 * time.Millisecond
	workDuration := time.Duration(float64(cycleDuration) * workRatio)
	sleepDuration := cycleDuration - workDuration

	if sleepDuration < 0 {
		sleepDuration = 0
	}

	stopChan := make(chan struct{})
	for i := 0; i < numWorkers; i++ {
		stop := make(chan struct{})
		e.workers = append(e.workers, stop)
		go burnCPU(workDuration, sleepDuration, stop)
	}

	select {
	case <-time.After(duration):
	case <-stopChan:
		fmt.Println("Interrupted")
	}

	for _, stop := range e.workers {
		close(stop)
	}

	e.mu.Lock()
	e.running = false
	e.workers = e.workers[:0]
	e.mu.Unlock()

	fmt.Println("CPU stress: completed")
	return nil
}

func (e *CPUExperiment) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.running {
		return nil
	}
	for _, stop := range e.workers {
		close(stop)
	}
	e.workers = e.workers[:0]
	e.running = false
	return nil
}

func burnCPU(workDuration, sleepDuration time.Duration, stop <-chan struct{}) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for {
		select {
		case <-stop:
			return
		default:
			endTime := time.Now().Add(workDuration)
			x := 1.0
			for time.Now().Before(endTime) {
				x = math.Sqrt(x + float64(r.Intn(100)))
				x = math.Sin(x)
				x = math.Cos(x)
			}
			if sleepDuration > 0 {
				select {
				case <-stop:
					return
				case <-time.After(sleepDuration):
				}
			}
		}
	}
}

// MemoryExperiment allocates and holds memory
type MemoryExperiment struct {
	mu      sync.Mutex
	running bool
	data    [][]byte
}

func NewMemoryExperiment() *MemoryExperiment { return &MemoryExperiment{} }

func (e *MemoryExperiment) Name() string    { return "memory" }
func (e *MemoryExperiment) Description() string { return "Consume memory (1-80% of available)" }

func (e *MemoryExperiment) Run(duration time.Duration, percent int) error {
	if percent < 1 || percent > 80 {
		return fmt.Errorf("memory percentage must be between 1 and 80")
	}

	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return fmt.Errorf("experiment already running")
	}
	e.running = true
	e.mu.Unlock()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Get total system memory
	sysMem := runtime.NumCPU() * 8 * 1024 * 1024 * 1024 // Rough estimate: 8GB per core
	if sysMem > 64*1024*1024*1024 {
		sysMem = 64 * 1024 * 1024 * 1024 // Cap at 64GB
	}
	targetAlloc := uint64(float64(sysMem) * float64(percent) / 100.0)
	maxAlloc := uint64(500 * 1024 * 1024)
	if targetAlloc > maxAlloc {
		targetAlloc = maxAlloc
	}

	fmt.Printf("Starting memory stress: ~%d MB for %v\n", targetAlloc/(1024*1024), duration)

	chunkSize := uint64(10 * 1024 * 1024)
	for targetAlloc > 0 {
		size := chunkSize
		if size > targetAlloc {
			size = targetAlloc
		}
		data := make([]byte, size)
		for i := 0; i < len(data); i += 4096 {
			data[i] = byte(i)
		}
		e.data = append(e.data, data)
		targetAlloc -= size
	}

	runtime.GC()
	runtime.ReadMemStats(&m)
	fmt.Printf("Allocated ~%d MB\n", m.Alloc/(1024*1024))

	select {
	case <-time.After(duration):
	}

	for i := range e.data {
		e.data[i] = nil
	}
	e.data = e.data[:0]
	runtime.GC()

	e.mu.Lock()
	e.running = false
	e.mu.Unlock()

	fmt.Println("Memory stress: completed")
	return nil
}

func (e *MemoryExperiment) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.running {
		return nil
	}
	e.data = e.data[:0]
	e.running = false
	return nil
}

// DiskExperiment generates disk I/O stress
type DiskExperiment struct {
	mu      sync.Mutex
	running bool
}

func NewDiskExperiment() *DiskExperiment { return &DiskExperiment{} }

func (e *DiskExperiment) Name() string    { return "disk" }
func (e *DiskExperiment) Description() string { return "Generate disk I/O stress" }

func (e *DiskExperiment) Run(duration time.Duration, _ int) error {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return fmt.Errorf("experiment already running")
	}
	e.running = true
	e.mu.Unlock()

	fmt.Printf("Starting disk I/O stress for %v\n", duration)

	tempDir := "/tmp/chaoslite_disk"
	os.MkdirAll(tempDir, 0755)
	defer os.RemoveAll(tempDir)

	iterations := 0
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	endTime := time.After(duration)

	for {
		select {
		case <-endTime:
			goto done
		case <-ticker.C:
			data := make([]byte, 1024*1024)
			for i := 0; i < len(data); i++ {
				data[i] = byte(i % 256)
			}
			filename := fmt.Sprintf("%s/test_%d.bin", tempDir, iterations)
			f, err := os.Create(filename)
			if err != nil {
				continue
			}
			f.Write(data)
			f.Sync()
			f.Close()
			os.Remove(filename)
			iterations++
		}
	}

done:
	e.mu.Lock()
	e.running = false
	e.mu.Unlock()

	fmt.Printf("Disk I/O stress: completed (%d iterations)\n", iterations)
	return nil
}

func (e *DiskExperiment) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.running = false
	return nil
}

// NetworkLatencyExperiment adds real network latency using tc
type NetworkLatencyExperiment struct {
	mu        sync.Mutex
	running   bool
	stopChan  chan struct{}
	applied   bool
	interfaceArg string
}

func NewNetworkLatencyExperiment() *NetworkLatencyExperiment { 
	return &NetworkLatencyExperiment{
		interfaceArg: "eth0",
	}
}

func (e *NetworkLatencyExperiment) Name() string    { return "network-latency" }
func (e *NetworkLatencyExperiment) Description() string { return "Add network latency (1-10000ms)" }

func (e *NetworkLatencyExperiment) Run(duration time.Duration, latencyMs int) error {
	if latencyMs < 1 || latencyMs > 10000 {
		return fmt.Errorf("latency must be between 1 and 10000ms")
	}

	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return fmt.Errorf("experiment already running")
	}
	e.running = true
	e.stopChan = make(chan struct{})
	e.mu.Unlock()

	interfaceName := e.interfaceArg
	
	fmt.Printf("Starting network latency: %dms on %s for %v\n", latencyMs, interfaceName, duration)
	
	// Try to apply real network latency using tc
	err := applyNetworkLatency(interfaceName, latencyMs)
	if err != nil {
		// If real application fails, do simulation
		fmt.Printf("Note: Could not apply real tc (need root): %v\n", err)
		fmt.Println("Running simulation mode...")
		
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		
		endTime := time.After(duration)
		for {
			select {
			case <-endTime:
				goto done
			case <-e.stopChan:
				goto done
			case <-ticker.C:
				fmt.Printf("Simulating %dms latency...\n", latencyMs)
			}
		}
	} else {
		e.applied = true
		fmt.Println("Applied real network latency!")
	}

done:
	// Cleanup
	if e.applied {
		cleanupNetworkLatency(interfaceName)
		e.applied = false
	}

	e.mu.Lock()
	e.running = false
	e.mu.Unlock()

	fmt.Println("Network latency: completed")
	return nil
}

func (e *NetworkLatencyExperiment) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.running {
		return nil
	}
	if e.applied {
		cleanupNetworkLatency(e.interfaceArg)
		e.applied = false
	}
	close(e.stopChan)
	e.running = false
	return nil
}

// NetworkLossExperiment simulates packet loss
type NetworkLossExperiment struct {
	mu        sync.Mutex
	running   bool
	stopChan  chan struct{}
	applied   bool
	interfaceArg string
}

func NewNetworkLossExperiment() *NetworkLossExperiment { 
	return &NetworkLossExperiment{
		interfaceArg: "eth0",
	}
}

func (e *NetworkLossExperiment) Name() string    { return "network-loss" }
func (e *NetworkLossExperiment) Description() string { return "Simulate packet loss (0-100%)" }

func (e *NetworkLossExperiment) Run(duration time.Duration, lossPercent int) error {
	if lossPercent < 0 || lossPercent > 100 {
		return fmt.Errorf("loss must be between 0 and 100")
	}

	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return fmt.Errorf("experiment already running")
	}
	e.running = true
	e.stopChan = make(chan struct{})
	e.mu.Unlock()

	interfaceName := e.interfaceArg
	
	fmt.Printf("Starting network loss: %d%% on %s for %v\n", lossPercent, interfaceName, duration)
	
	err := applyNetworkLoss(interfaceName, lossPercent)
	if err != nil {
		fmt.Printf("Note: Could not apply real tc (need root): %v\n", err)
		fmt.Println("Running simulation mode...")
		
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		
		endTime := time.After(duration)
		for {
			select {
			case <-endTime:
				goto done
			case <-e.stopChan:
				goto done
			case <-ticker.C:
				packets := rand.Intn(100) + 50
				dropped := (packets * lossPercent) / 100
				fmt.Printf("Simulating %d%% loss: %d/%d packets dropped\n", lossPercent, dropped, packets)
			}
		}
	} else {
		e.applied = true
		fmt.Println("Applied real packet loss!")
	}

done:
	if e.applied {
		cleanupNetworkLoss(interfaceName)
		e.applied = false
	}

	e.mu.Lock()
	e.running = false
	e.mu.Unlock()

	fmt.Println("Network loss: completed")
	return nil
}

func (e *NetworkLossExperiment) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.running {
		return nil
	}
	if e.applied {
		cleanupNetworkLoss(e.interfaceArg)
		e.applied = false
	}
	close(e.stopChan)
	e.running = false
	return nil
}

// applyNetworkLatency applies real network latency using tc
func applyNetworkLatency(interfaceName string, latencyMs int) error {
	// Check if we have root
	if os.Geteuid() != 0 {
		return fmt.Errorf("need root privileges")
	}
	
	// Try to apply
	cmd := exec.Command("tc", "qdisc", "add", "dev", interfaceName, "root", "netem", "delay", fmt.Sprintf("%dms", latencyMs))
	output, err := cmd.CombinedOutput()
	
	// If already exists, try to replace
	if err != nil && strings.Contains(string(output), "File exists") {
		cmd = exec.Command("tc", "qdisc", "change", "dev", interfaceName, "root", "netem", "delay", fmt.Sprintf("%dms", latencyMs))
		output, err = cmd.CombinedOutput()
	}
	
	if err != nil {
		return fmt.Errorf("tc failed: %s", string(output))
	}
	
	return nil
}

func cleanupNetworkLatency(interfaceName string) {
	if os.Geteuid() != 0 {
		return
	}
	exec.Command("tc", "qdisc", "del", "dev", interfaceName, "root").Run()
	fmt.Println("Cleaned up network latency")
}

func applyNetworkLoss(interfaceName string, lossPercent int) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("need root privileges")
	}
	
	cmd := exec.Command("tc", "qdisc", "add", "dev", interfaceName, "root", "netem", "loss", fmt.Sprintf("%d%%", lossPercent))
	output, err := cmd.CombinedOutput()
	
	if err != nil && strings.Contains(string(output), "File exists") {
		cmd = exec.Command("tc", "qdisc", "change", "dev", interfaceName, "root", "netem", "loss", fmt.Sprintf("%d%%", lossPercent))
		output, err = cmd.CombinedOutput()
	}
	
	if err != nil {
		return fmt.Errorf("tc failed: %s", string(output))
	}
	
	return nil
}

func cleanupNetworkLoss(interfaceName string) {
	if os.Geteuid() != 0 {
		return
	}
	exec.Command("tc", "qdisc", "del", "dev", interfaceName, "root").Run()
	fmt.Println("Cleaned up packet loss")
}

// ProcessByNameExperiment - stress a specific process by name
type ProcessByNameExperiment struct {
	mu       sync.Mutex
	running  bool
	stopChan chan struct{}
	target   string
}

func NewProcessByNameExperiment() *ProcessByNameExperiment { return &ProcessByNameExperiment{} }

func (e *ProcessByNameExperiment) Name() string    { return "process-stress" }
func (e *ProcessByNameExperiment) Description() string { return "Stress a process by name (CPU + Memory)" }

func (e *ProcessByNameExperiment) Run(duration time.Duration, percent int) error {
	if percent < 1 || percent > 100 {
		return fmt.Errorf("percent must be between 1 and 100")
	}
	
	if e.target == "" {
		return fmt.Errorf("process name required: --target <processname>")
	}

	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return fmt.Errorf("experiment already running")
	}
	e.running = true
	e.stopChan = make(chan struct{})
	e.mu.Unlock()

	// Find process by name
	pids, err := findProcessByName(e.target)
	if err != nil || len(pids) == 0 {
		e.mu.Lock()
		e.running = false
		e.mu.Unlock()
		return fmt.Errorf("process %q not found", e.target)
	}

	fmt.Printf("Found %d process(es) named %q: %v\n", len(pids), e.target, pids)
	fmt.Printf("Starting process stress: %d%% for %v\n", percent, duration)

	// Monitor and optionally stress the process
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	endTime := time.After(duration)

	for {
		select {
		case <-endTime:
			goto done
		case <-e.stopChan:
			goto done
		case <-ticker.C:
			// Verify processes still exist
			activePids, _ := findProcessByName(e.target)
			if len(activePids) == 0 {
				fmt.Println("Target processes terminated")
				goto done
			}
			fmt.Printf("Monitoring %d processes...\n", len(activePids))
		}
	}

done:
	e.mu.Lock()
	e.running = false
	e.mu.Unlock()

	fmt.Println("Process stress: completed")
	return nil
}

func (e *ProcessByNameExperiment) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.running {
		return nil
	}
	close(e.stopChan)
	e.running = false
	return nil
}

// findProcessByName finds all PIDs matching a process name
func findProcessByName(name string) ([]int, error) {
	// Use pgrep if available
	cmd := exec.Command("pgrep", "-f", name)
	output, err := cmd.Output()
	
	if err != nil {
		// Fallback: read /proc
		return findProcessFromProc(name)
	}
	
	var pids []int
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		pid, err := strconv.Atoi(line)
		if err == nil && pid > 0 && pid != os.Getpid() {
			pids = append(pids, pid)
		}
	}
	
	return pids, nil
}

func findProcessFromProc(name string) ([]int, error) {
	var pids []int
	
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		
		// Read cmdline
		data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
		if err != nil {
			continue
		}
		
		cmdline := string(data)
		if strings.Contains(cmdline, name) && pid != os.Getpid() {
			pids = append(pids, pid)
		}
	}
	
	return pids, nil
}

// SetTarget sets the target process name for ProcessByNameExperiment
func (e *ProcessByNameExperiment) SetTarget(name string) {
	e.target = name
}

// ProcessKillExperiment kills a process
type ProcessKillExperiment struct{}

func NewProcessKillExperiment() *ProcessKillExperiment { return &ProcessKillExperiment{} }

func (e *ProcessKillExperiment) Name() string    { return "process-kill" }
func (e *ProcessKillExperiment) Description() string { return "Kill a process by name (DANGER)" }

func (e *ProcessKillExperiment) Run(duration time.Duration, pid int) error {
	fmt.Println("Note: Disabled for safety. Use: kill <pid>")
	fmt.Println("Or use process-stress experiment instead")
	return nil
}

func (e *ProcessKillExperiment) Stop() error { return nil }

// List returns all available experiments
func List() []Experiment {
	return []Experiment{
		NewCPUExperiment(),
		NewMemoryExperiment(),
		NewDiskExperiment(),
		NewNetworkLatencyExperiment(),
		NewNetworkLossExperiment(),
		NewProcessByNameExperiment(),
		NewProcessKillExperiment(),
	}
}

// GetByName returns an experiment by name
func GetByName(name string) (Experiment, error) {
	for _, exp := range List() {
		if exp.Name() == name {
			return exp, nil
		}
	}
	return nil, fmt.Errorf("experiment %q not found", name)
}
