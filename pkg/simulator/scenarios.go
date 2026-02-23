package simulator

import (
	"fmt"
)

// Scenario defines the interface for incident simulations
type Scenario interface {
	Name() string
	Description() string
	Validate(params map[string]interface{}) error
	Run(params map[string]interface{}) error
	Cleanup() error
}

// DatabaseDownScenario simulates database failure
type DatabaseDownScenario struct {
	name        string
	description string
	running     bool
}

// NewDatabaseDownScenario creates a new database down scenario
func NewDatabaseDownScenario() *DatabaseDownScenario {
	return &DatabaseDownScenario{
		name:        "database-down",
		description: "Simulate database connection failure",
	}
}

func (s *DatabaseDownScenario) Name() string        { return s.name }
func (s *DatabaseDownScenario) Description() string { return s.description }

func (s *DatabaseDownScenario) Validate(params map[string]interface{}) error { return nil }

func (s *DatabaseDownScenario) Run(params map[string]interface{}) error {
	s.running = true
	fmt.Println("Running database-down scenario - simulating DB failure")
	s.running = false
	return nil
}

func (s *DatabaseDownScenario) Cleanup() error {
	s.running = false
	return nil
}

// HighLoadScenario simulates traffic spike
type HighLoadScenario struct {
	name        string
	description string
	running     bool
}

// NewHighLoadScenario creates a new high load scenario
func NewHighLoadScenario() *HighLoadScenario {
	return &HighLoadScenario{
		name:        "high-load",
		description: "Simulate traffic spike",
	}
}

func (s *HighLoadScenario) Name() string        { return s.name }
func (s *HighLoadScenario) Description() string { return s.description }

func (s *HighLoadScenario) Validate(params map[string]interface{}) error { return nil }

func (s *HighLoadScenario) Run(params map[string]interface{}) error {
	s.running = true
	fmt.Println("Running high-load scenario - simulating traffic spike")
	s.running = false
	return nil
}

func (s *HighLoadScenario) Cleanup() error {
	s.running = false
	return nil
}

// MemoryLeakScenario simulates memory leak
type MemoryLeakScenario struct {
	name        string
	description string
	running     bool
}

// NewMemoryLeakScenario creates a new memory leak scenario
func NewMemoryLeakScenario() *MemoryLeakScenario {
	return &MemoryLeakScenario{
		name:        "memory-leak",
		description: "Simulate gradual memory consumption",
	}
}

func (s *MemoryLeakScenario) Name() string        { return s.name }
func (s *MemoryLeakScenario) Description() string { return s.description }

func (s *MemoryLeakScenario) Validate(params map[string]interface{}) error { return nil }

func (s *MemoryLeakScenario) Run(params map[string]interface{}) error {
	s.running = true
	fmt.Println("Running memory-leak scenario - simulating gradual memory consumption")
	s.running = false
	return nil
}

func (s *MemoryLeakScenario) Cleanup() error {
	s.running = false
	return nil
}

// SlowResponseScenario simulates slow API responses
type SlowResponseScenario struct {
	name        string
	description string
	running     bool
}

// NewSlowResponseScenario creates a new slow response scenario
func NewSlowResponseScenario() *SlowResponseScenario {
	return &SlowResponseScenario{
		name:        "slow-response",
		description: "Simulate slow API responses",
	}
}

func (s *SlowResponseScenario) Name() string        { return s.name }
func (s *SlowResponseScenario) Description() string { return s.description }

func (s *SlowResponseScenario) Validate(params map[string]interface{}) error { return nil }

func (s *SlowResponseScenario) Run(params map[string]interface{}) error {
	s.running = true
	fmt.Println("Running slow-response scenario - simulating slow API responses")
	s.running = false
	return nil
}

func (s *SlowResponseScenario) Cleanup() error {
	s.running = false
	return nil
}

// ServiceCrashScenario simulates service crash
type ServiceCrashScenario struct {
	name        string
	description string
	running     bool
}

// NewServiceCrashScenario creates a new service crash scenario
func NewServiceCrashScenario() *ServiceCrashScenario {
	return &ServiceCrashScenario{
		name:        "service-crash",
		description: "Simulate service crash and recovery",
	}
}

func (s *ServiceCrashScenario) Name() string        { return s.name }
func (s *ServiceCrashScenario) Description() string { return s.description }

func (s *ServiceCrashScenario) Validate(params map[string]interface{}) error { return nil }

func (s *ServiceCrashScenario) Run(params map[string]interface{}) error {
	s.running = true
	fmt.Println("Running service-crash scenario - simulating service crash and recovery")
	s.running = false
	return nil
}

func (s *ServiceCrashScenario) Cleanup() error {
	s.running = false
	return nil
}

// GetAllScenarios returns all available scenarios
func GetAllScenarios() []Scenario {
	return []Scenario{
		NewDatabaseDownScenario(),
		NewHighLoadScenario(),
		NewMemoryLeakScenario(),
		NewSlowResponseScenario(),
		NewServiceCrashScenario(),
	}
}
