// Package cpuinfo reads and parses CPU utilization statistics from the
// Linux pseudo-file /proc/stat.
//
// CPU utilization cannot be computed from a single reading of /proc/stat
// because the file only exposes cumulative jiffie counters since boot.
// Instead, two snapshots separated by a short interval are compared and
// the utilization is derived from the delta.
package cpuinfo

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const procStatPath = "/proc/stat"

// times holds the raw jiffie counters for one CPU line of /proc/stat.
// Field order matches the kernel's documented layout for "cpu" lines.
type times struct {
	user, nice, system, idle, iowait, irq, softirq, steal uint64
}

// total returns the sum of all counted jiffies for this CPU.
func (t times) total() uint64 {
	return t.user + t.nice + t.system + t.idle + t.iowait + t.irq + t.softirq + t.steal
}

// idleTotal returns the jiffies considered "idle" (idle + iowait).
func (t times) idleTotal() uint64 {
	return t.idle + t.iowait
}

// Core represents utilization for a single CPU core.
type Core struct {
	Name        string  `json:"name"`
	UsedPercent float64 `json:"used_percent"`
}

// Stats represents a CPU utilization snapshot computed by comparing two
// samples of /proc/stat taken `Interval` apart.
type Stats struct {
	IntervalMS    int64   `json:"interval_ms"`
	LogicalCPUs   int     `json:"logical_cpus"`
	UsedPercent   float64 `json:"used_percent"`
	UserPercent   float64 `json:"user_percent"`
	SystemPercent float64 `json:"system_percent"`
	IdlePercent   float64 `json:"idle_percent"`
	PerCore       []Core  `json:"per_core"`
}

// readStat reads /proc/stat and returns the "cpu" (aggregate) line plus
// each individual "cpuN" line, keyed by label (e.g. "cpu", "cpu0", "cpu1").
func readStat() (map[string]times, error) {
	f, err := os.Open(procStatPath)
	if err != nil {
		return nil, fmt.Errorf("cpuinfo: opening %s: %w", procStatPath, err)
	}
	defer f.Close()

	result := make(map[string]times)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 5 || !strings.HasPrefix(fields[0], "cpu") {
			continue
		}
		vals := make([]uint64, 8)
		for i := 1; i < len(fields) && i <= 8; i++ {
			v, err := strconv.ParseUint(fields[i], 10, 64)
			if err != nil {
				continue
			}
			vals[i-1] = v
		}
		result[fields[0]] = times{
			user: vals[0], nice: vals[1], system: vals[2], idle: vals[3],
			iowait: vals[4], irq: vals[5], softirq: vals[6], steal: vals[7],
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("cpuinfo: scanning %s: %w", procStatPath, err)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("cpuinfo: no cpu lines found in %s", procStatPath)
	}
	return result, nil
}

// Sample measures CPU utilization by taking two snapshots of /proc/stat
// separated by the given interval, then computing the percentage of time
// spent in each state over that window. A longer interval yields a more
// stable, representative reading; 100-500ms is typically sufficient.
func Sample(interval time.Duration) (Stats, error) {
	before, err := readStat()
	if err != nil {
		return Stats{}, err
	}
	time.Sleep(interval)
	after, err := readStat()
	if err != nil {
		return Stats{}, err
	}

	agg, ok := deltaPercent(before["cpu"], after["cpu"])
	if !ok {
		return Stats{}, fmt.Errorf("cpuinfo: no delta between samples, interval too short")
	}

	stats := Stats{
		IntervalMS:    interval.Milliseconds(),
		UsedPercent:   agg.used,
		UserPercent:   agg.user,
		SystemPercent: agg.system,
		IdlePercent:   agg.idle,
	}

	var coreNames []string
	for name := range after {
		if name == "cpu" {
			continue
		}
		coreNames = append(coreNames, name)
	}
	sort.Strings(coreNames)
	stats.LogicalCPUs = len(coreNames)

	for _, name := range coreNames {
		if p, ok := deltaPercent(before[name], after[name]); ok {
			stats.PerCore = append(stats.PerCore, Core{Name: name, UsedPercent: p.used})
		}
	}

	return stats, nil
}

type percentages struct {
	used, user, system, idle float64
}

// deltaPercent computes utilization percentages between two snapshots of
// the same CPU line. Returns ok=false if no time elapsed between samples.
func deltaPercent(a, b times) (percentages, bool) {
	totalDelta := b.total() - a.total()
	if totalDelta == 0 {
		return percentages{}, false
	}
	idleDelta := b.idleTotal() - a.idleTotal()
	userDelta := b.user - a.user
	systemDelta := b.system - a.system

	f := float64(totalDelta)
	return percentages{
		used:   round2((1 - float64(idleDelta)/f) * 100),
		user:   round2(float64(userDelta) / f * 100),
		system: round2(float64(systemDelta) / f * 100),
		idle:   round2(float64(idleDelta) / f * 100),
	}, true
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
