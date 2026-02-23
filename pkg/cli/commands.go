package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/chinna250801/chaoslite/pkg/config"
	"github.com/chinna250801/chaoslite/pkg/experiments"
	"github.com/chinna250801/chaoslite/pkg/logger"
	"github.com/spf13/cobra"
)

// activeExperiments tracks running experiments
var activeExperiments = make(map[string]experiments.Experiment)

// RunResult stores experiment results for JSON output
type RunResult struct {
	Experiment string        `json:"experiment"`
	Success    bool          `json:"success"`
	Duration   float64       `json:"duration_seconds"`
	Error      string        `json:"error,omitempty"`
}

// Execute runs the CLI
func Execute(cfg *config.Config, log *logger.Logger) error {
	rootCmd := &cobra.Command{
		Use:   "chaoslite",
		Short: "ChaosLite - Developer-friendly chaos engineering",
		Long:  "A safe, simple chaos engineering CLI tool for developers",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("ChaosLite - Developer-friendly chaos engineering")
			fmt.Println("Use 'chaoslite --help' for more information")
		},
	}

	rootCmd.AddCommand(runCmd(cfg, log))
	rootCmd.AddCommand(simulateCmd(cfg, log))
	rootCmd.AddCommand(listCmd(log))
	rootCmd.AddCommand(statusCmd(log))
	rootCmd.AddCommand(stopCmd(log))
	rootCmd.AddCommand(versionCmd())

	return rootCmd.Execute()
}

var (
	duration     int
	load         int
	pid          int
	dryRun       bool
	quiet        bool
	jsonOut      bool
	target       string
	preset       string
	interfaceArg string
)

func runCmd(cfg *config.Config, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run <experiment>",
		Short: "Run a chaos experiment",
		Long: `Run a chaos experiment to test system resilience.
		
Examples:
  chaoslite run cpu --duration 30 --load 80
  chaoslite run memory --duration 60 --load 50
  chaoslite run process-stress --target nginx --duration 30
  chaoslite run cpu --preset heavy
  chaoslite run network-latency --interface eth0 --latency 100`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			expName := args[0]

			// Apply preset if specified (only if duration not explicitly set)
			if preset != "" {
				d, l := applyPreset(preset)
				// Only apply preset duration if user didn't explicitly set it
				// Check if duration is still at default value
				if duration == cfg.Defaults.Duration && d > 0 {
					duration = d
				}
				if l > 0 {
					load = l
				}
				if !quiet {
					fmt.Printf("Using preset '%s': duration=%ds, load=%d%%\n", preset, duration, load)
				}
			}

			// Check whitelist
			if len(cfg.Safety.AllowedExperiments) > 0 {
				allowed := false
				for _, exp := range cfg.Safety.AllowedExperiments {
					if exp == expName {
						allowed = true
						break
					}
				}
				if !allowed {
					return fmt.Errorf("experiment %q not allowed. Allowed: %v", expName, cfg.Safety.AllowedExperiments)
				}
			}

			// Check duration limit
			if duration > cfg.Safety.MaxDuration {
				return fmt.Errorf("duration %ds exceeds max %ds", duration, cfg.Safety.MaxDuration)
			}

			// Dry run
			if dryRun {
				msg := fmt.Sprintf("[DRY RUN] Would run %s for %ds with load %d%%", expName, duration, load)
				if target != "" {
					msg += fmt.Sprintf(" (target: %s)", target)
				}
				if interfaceArg != "" {
					msg += fmt.Sprintf(" (interface: %s)", interfaceArg)
				}
				log.Info(msg)
				if !quiet {
					fmt.Println(msg)
				}
				return nil
			}

			// Get experiment
			exp, err := experiments.GetByName(expName)
			if err != nil {
				return err
			}

			// Pass target to experiment if it supports it
			if target != "" {
				if p, ok := exp.(*experiments.ProcessByNameExperiment); ok {
					p.SetTarget(target)
				}
			}

			// Confirmation for dangerous experiments
			if cfg.Safety.RequireConfirmation && !quiet {
				fmt.Printf("Running experiment: %s\n", expName)
				fmt.Printf("Duration: %ds, Load: %d%%\n", duration, load)
				if target != "" {
					fmt.Printf("Target: %s\n", target)
				}
				if interfaceArg != "" {
					fmt.Printf("Interface: %s\n", interfaceArg)
				}
				fmt.Print("Continue? (y/N): ")
				reader := bufio.NewReader(os.Stdin)
				line, _ := reader.ReadString('\n')
				line = strings.TrimSpace(line)
				if line != "y" && line != "Y" {
					fmt.Println("Cancelled.")
					return nil
				}
			}

			// Run experiment
			log.Info(fmt.Sprintf("Starting experiment: %s", expName))
			if !quiet {
				fmt.Printf("Starting %s...\n", expName)
			}

			startTime := time.Now()
			activeExperiments[expName] = exp

			err = exp.Run(time.Duration(duration)*time.Second, load)
			elapsed := time.Since(startTime)

			if err != nil {
				log.Error(fmt.Sprintf("Experiment error: %v", err))
				if jsonOut {
					printJSON(RunResult{
						Experiment: expName,
						Success:    false,
						Duration:   elapsed.Seconds(),
						Error:      err.Error(),
					})
				}
				return err
			}

			delete(activeExperiments, expName)
			log.Info(fmt.Sprintf("Completed experiment: %s", expName))

			if jsonOut {
				printJSON(RunResult{
					Experiment: expName,
					Success:    true,
					Duration:   elapsed.Seconds(),
				})
			} else if !quiet {
				fmt.Println("Completed.")
			}

			return nil
		},
	}

	cmd.Flags().IntVarP(&duration, "duration", "d", cfg.Defaults.Duration, "Duration in seconds")
	cmd.Flags().IntVarP(&load, "load", "l", cfg.Defaults.LoadPercent, "Load/value (1-100)")
	cmd.Flags().StringVar(&target, "target", "", "Target process name")
	cmd.Flags().StringVar(&interfaceArg, "interface", "eth0", "Network interface")
	cmd.Flags().StringVar(&preset, "preset", "", "Preset: light, medium, heavy")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview without executing")
	cmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "Minimal output")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "JSON output")

	return cmd
}

// applyPreset returns (duration, load) based on preset name
func applyPreset(name string) (int, int) {
	switch strings.ToLower(name) {
	case "light":
		return 10, 10
	case "medium":
		return 30, 50
	case "heavy":
		return 60, 80
	default:
		return 0, 0
	}
}

func printJSON(result RunResult) {
	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "JSON error: %v\n", err)
		return
	}
	fmt.Println(string(output))
}

func simulateCmd(cfg *config.Config, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "simulate <scenario>",
		Short: "Run an incident simulation",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			scenario := args[0]

			validScenarios := map[string]bool{
				"database-down": true,
				"high-load":     true,
				"memory-leak":   true,
				"slow-response": true,
				"service-crash": true,
			}

			if !validScenarios[scenario] {
				return fmt.Errorf("unknown scenario: %s", scenario)
			}

			if dryRun {
				fmt.Printf("[DRY RUN] Would run scenario: %s for %ds\n", scenario, duration)
				return nil
			}

			if cfg.Safety.RequireConfirmation && !quiet {
				fmt.Printf("Running scenario: %s\n", scenario)
				fmt.Print("Continue? (y/N): ")
				reader := bufio.NewReader(os.Stdin)
				line, _ := reader.ReadString('\n')
				line = strings.TrimSpace(line)
				if line != "y" && line != "Y" {
					fmt.Println("Cancelled.")
					return nil
				}
			}

			log.Info(fmt.Sprintf("Starting scenario: %s", scenario))
			if !quiet {
				fmt.Printf("Starting %s simulation...\n", scenario)
			}

			time.Sleep(time.Duration(duration) * time.Second)

			if jsonOut {
				printJSON(RunResult{
					Experiment: "simulate-" + scenario,
					Success:    true,
					Duration:   float64(duration),
				})
			} else if !quiet {
				fmt.Println("Completed.")
			}
			log.Info(fmt.Sprintf("Completed scenario: %s", scenario))

			return nil
		},
	}

	cmd.Flags().IntVarP(&duration, "duration", "d", cfg.Defaults.Duration, "Duration in seconds")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview without executing")
	cmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "Minimal output")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "JSON output")

	return cmd
}

func listCmd(log *logger.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List available experiments and scenarios",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("\n=== Chaos Experiments ===")
			fmt.Println("  cpu               Stress CPU (0-100%)")
			fmt.Println("  memory            Consume memory (1-80%)")
			fmt.Println("  disk              Generate disk I/O")
			fmt.Println("  network-latency   Add latency (1-10000ms)")
			fmt.Println("  network-loss      Packet loss (0-100%)")
			fmt.Println("  process-stress    Stress process by name")
			fmt.Println("  process-kill     Kill process (DISABLED)")

			fmt.Println("\n=== Incident Scenarios ===")
			fmt.Println("  database-down    Simulate DB failure")
			fmt.Println("  high-load        Traffic spike")
			fmt.Println("  memory-leak      Memory leak")
			fmt.Println("  slow-response   Slow API")
			fmt.Println("  service-crash   Crash")

			fmt.Println("\n=== Presets ===")
			fmt.Println("  --preset light   (10%, 10s)")
			fmt.Println("  --preset medium  (50%, 30s)")
			fmt.Println("  --preset heavy  (80%, 60s)")
			fmt.Println()
		},
	}
}

func statusCmd(log *logger.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show running experiments",
		Run: func(cmd *cobra.Command, args []string) {
			if len(activeExperiments) == 0 {
				fmt.Println("No active experiments.")
				return
			}

			fmt.Println("Active Experiments:")
			for name := range activeExperiments {
				fmt.Printf("  %s - running\n", name)
			}
		},
	}
}

func stopCmd(log *logger.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "stop <experiment>",
		Short: "Stop a running experiment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			exp, ok := activeExperiments[name]
			if !ok {
				return fmt.Errorf("no active experiment: %s", name)
			}

			err := exp.Stop()
			if err != nil {
				return err
			}

			delete(activeExperiments, name)
			fmt.Printf("Stopped %s\n", name)
			log.Info(fmt.Sprintf("Stopped experiment: %s", name))

			return nil
		},
	}
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("ChaosLite v0.2.0")
			fmt.Println("Developer-friendly chaos engineering tool")
			fmt.Println()
			fmt.Println("Features:")
			fmt.Println("  - Real CPU/Memory/Disk stress")
			fmt.Println("  - Real network chaos (requires root)")
			fmt.Println("  - Process targeting by name")
			fmt.Println("  - Presets (light/medium/heavy)")
			fmt.Println("  - JSON output for monitoring")
			fmt.Println("  - Safety: whitelist, limits, confirmation")
		},
	}
}
