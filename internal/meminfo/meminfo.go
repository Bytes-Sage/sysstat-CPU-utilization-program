// Package meminfo reads and parses memory statistics from the Linux
// pseudo-file /proc/meminfo.
package meminfo

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Stats represents a snapshot of system memory utilization, derived from
// /proc/meminfo. All byte-oriented fields are expressed in kibibytes (KiB),
// matching the native unit reported by the kernel, except for the
// convenience fields *Bytes and *Percent.
type Stats struct {
	TotalKB     uint64  `json:"total_kb"`
	FreeKB      uint64  `json:"free_kb"`
	AvailableKB uint64  `json:"available_kb"`
	UsedKB      uint64  `json:"used_kb"`
	BuffersKB   uint64  `json:"buffers_kb"`
	CachedKB    uint64  `json:"cached_kb"`
	SwapTotalKB uint64  `json:"swap_total_kb"`
	SwapFreeKB  uint64  `json:"swap_free_kb"`
	SwapUsedKB  uint64  `json:"swap_used_kb"`
	UsedPercent float64 `json:"used_percent"`
	SwapPercent float64 `json:"swap_used_percent"`
}

const procMeminfoPath = "/proc/meminfo"

// Read reads and parses /proc/meminfo, returning a populated Stats struct.
func Read() (Stats, error) {
	f, err := os.Open(procMeminfoPath)
	if err != nil {
		return Stats{}, fmt.Errorf("meminfo: opening %s: %w", procMeminfoPath, err)
	}
	defer f.Close()
	return parse(f)
}

// parse extracts the fields we care about from an io.Reader formatted like
// /proc/meminfo, i.e. lines of the form:
//
//	MemTotal:       16384000 kB
func parse(f *os.File) (Stats, error) {
	raw := make(map[string]uint64)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			// Skip lines that don't have a numeric value we can parse.
			continue
		}
		raw[key] = value
	}
	if err := scanner.Err(); err != nil {
		return Stats{}, fmt.Errorf("meminfo: scanning %s: %w", procMeminfoPath, err)
	}

	s := Stats{
		TotalKB:     raw["MemTotal"],
		FreeKB:      raw["MemFree"],
		AvailableKB: raw["MemAvailable"],
		BuffersKB:   raw["Buffers"],
		CachedKB:    raw["Cached"],
		SwapTotalKB: raw["SwapTotal"],
		SwapFreeKB:  raw["SwapFree"],
	}

	// MemAvailable is the kernel's best estimate of memory available for
	// new applications without swapping. Fall back to MemFree if the
	// kernel is old enough not to report it (pre-3.14).
	available := s.AvailableKB
	if available == 0 {
		available = s.FreeKB
	}
	if s.TotalKB >= available {
		s.UsedKB = s.TotalKB - available
	}
	if s.TotalKB > 0 {
		s.UsedPercent = round2(float64(s.UsedKB) / float64(s.TotalKB) * 100)
	}

	if s.SwapTotalKB >= s.SwapFreeKB {
		s.SwapUsedKB = s.SwapTotalKB - s.SwapFreeKB
	}
	if s.SwapTotalKB > 0 {
		s.SwapPercent = round2(float64(s.SwapUsedKB) / float64(s.SwapTotalKB) * 100)
	}

	return s, nil
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
