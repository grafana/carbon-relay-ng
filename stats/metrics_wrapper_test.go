package stats

import "testing"

// looking up an existing timer must not create a new meter: go-metrics registers
// every meter in a global arbiter that ticks it every 5s and never releases it
func TestTimerLookupDoesNotCreateMeter(t *testing.T) {
	Timer("test.lookup")
	Counter("test.lookup")
	timerAllocs := testing.AllocsPerRun(100, func() { Timer("test.lookup") })
	counterAllocs := testing.AllocsPerRun(100, func() { Counter("test.lookup") })
	if timerAllocs > counterAllocs {
		t.Errorf("Timer lookup of an existing key allocates %.0f objects, Counter %.0f: a new timer (and meter) is built on each call", timerAllocs, counterAllocs)
	}
}
