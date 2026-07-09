package cpuinfo

import "testing"

func TestDeltaPercent(t *testing.T) {
	// Simulate a CPU that was busy 50% of the interval: idle grows by 50
	// jiffies while total grows by 100.
	before := times{user: 100, system: 50, idle: 850}
	after := times{user: 130, system: 65, idle: 900}
	// totalDelta = (130+65+900) - (100+50+850) = 1095 - 1000 = 95
	// idleDelta = 50 -> used = (1 - 50/95) * 100 ≈ 47.37

	p, ok := deltaPercent(before, after)
	if !ok {
		t.Fatalf("deltaPercent returned ok=false, want true")
	}
	if p.used <= 0 || p.used >= 100 {
		t.Errorf("used percent = %v, want value in (0,100)", p.used)
	}
	if p.idle <= 0 || p.idle >= 100 {
		t.Errorf("idle percent = %v, want value in (0,100)", p.idle)
	}
	sum := p.used + p.idle
	if sum < 99.5 || sum > 100.5 {
		t.Errorf("used+idle = %v, want ~100", sum)
	}
}

func TestDeltaPercentNoElapsedTime(t *testing.T) {
	same := times{user: 100, system: 50, idle: 850}
	_, ok := deltaPercent(same, same)
	if ok {
		t.Errorf("deltaPercent with identical snapshots returned ok=true, want false")
	}
}
