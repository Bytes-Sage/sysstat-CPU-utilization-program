// Command sysstat reads memory and CPU utilization from the Linux
// pseudo-filesystem (/proc/meminfo and /proc/stat) and prints a JSON
// snapshot to stdout.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"sysstat/internal/cpuinfo"
	"sysstat/internal/meminfo"
)

// Report is the top-level JSON document printed by the program.
type Report struct {
	Timestamp string        `json:"timestamp"`
	Hostname  string        `json:"hostname,omitempty"`
	Memory    meminfo.Stats `json:"memory"`
	CPU       cpuinfo.Stats `json:"cpu"`
}

func main() {
	interval := flag.Duration("interval", 200*time.Millisecond,
		"sampling window used to measure CPU utilization (e.g. 200ms, 1s)")
	pretty := flag.Bool("pretty", true, "pretty-print JSON output")
	flag.Parse()

	if err := run(*interval, *pretty); err != nil {
		fmt.Fprintln(os.Stderr, "sysstat: error:", err)
		os.Exit(1)
	}
}

func run(interval time.Duration, pretty bool) error {
	mem, err := meminfo.Read()
	if err != nil {
		return fmt.Errorf("reading memory stats: %w", err)
	}

	cpu, err := cpuinfo.Sample(interval)
	if err != nil {
		return fmt.Errorf("reading cpu stats: %w", err)
	}

	hostname, _ := os.Hostname() // non-fatal if unavailable

	report := Report{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Hostname:  hostname,
		Memory:    mem,
		CPU:       cpu,
	}

	var out []byte
	if pretty {
		out, err = json.MarshalIndent(report, "", "  ")
	} else {
		out, err = json.Marshal(report)
	}
	if err != nil {
		return fmt.Errorf("encoding JSON: %w", err)
	}

	fmt.Println(string(out))
	return nil
}
