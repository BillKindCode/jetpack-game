package hud

import "testing"

func TestSetMaxOxygenCapacity(t *testing.T) {
	h := &Hud{oxygenBar: NewProgressbar(0, 0, 100, 10, 1, 2, false)}
	for i := 0; i < 2; i++ {
		h.Update()
	}
	h.SetMaxOxygenCapacity()
	if !h.oxygenBar.IsFull() {
		t.Fatal("oxygen bar did not refill")
	}
	for i := 0; i < 2; i++ {
		h.Update()
	}
	if !h.oxygenBar.IsFull() {
		t.Fatal("oxygen dropped before the full delay elapsed")
	}
	h.Update()
	if h.oxygenBar.percentage != maxPercentage-1 {
		t.Fatal("oxygen did not resume decreasing after the delay")
	}
}
