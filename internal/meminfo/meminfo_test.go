package meminfo

import (
	"os"
	"path/filepath"
	"testing"
)

const fixture = `MemTotal:       16384000 kB
MemFree:         8192000 kB
MemAvailable:   10240000 kB
Buffers:          512000 kB
Cached:          2048000 kB
SwapTotal:       2048000 kB
SwapFree:        1024000 kB
`

func TestParse(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "meminfo")
	if err := os.WriteFile(path, []byte(fixture), 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("opening fixture: %v", err)
	}
	defer f.Close()

	got, err := parse(f)
	if err != nil {
		t.Fatalf("parse returned error: %v", err)
	}

	if got.TotalKB != 16384000 {
		t.Errorf("TotalKB = %d, want 16384000", got.TotalKB)
	}
	if got.AvailableKB != 10240000 {
		t.Errorf("AvailableKB = %d, want 10240000", got.AvailableKB)
	}
	wantUsed := uint64(16384000 - 10240000)
	if got.UsedKB != wantUsed {
		t.Errorf("UsedKB = %d, want %d", got.UsedKB, wantUsed)
	}
	if got.SwapUsedKB != 1024000 {
		t.Errorf("SwapUsedKB = %d, want 1024000", got.SwapUsedKB)
	}
	if got.UsedPercent <= 0 || got.UsedPercent >= 100 {
		t.Errorf("UsedPercent = %v, want value in (0,100)", got.UsedPercent)
	}
}
