package hud

import "testing"

func TestLowOxygenWarning(t *testing.T) {
	bar := NewProgressbar(0, 0, 100, 20, 50, 120, false)
	h := &Hud{oxygenBar: bar}
	normal := bar.background
	advance := func(ticks int) {
		for i := 0; i < ticks; i++ {
			h.Update()
		}
	}

	advance(30)
	if bar.background != normal {
		t.Fatal("oxygen warning started at 50%")
	}
	advance(90)
	if bar.percentage != 50 || bar.background != normal {
		t.Fatal("oxygen changed before the drain timer elapsed")
	}

	advance(30)
	if bar.percentage != 49 {
		t.Fatalf("expected 49%% oxygen, got %d%%", bar.percentage)
	}
	warning := bar.background
	if warning.R <= warning.G || warning.R <= warning.B {
		t.Fatalf("expected a red warning below 50%%, got %v", warning)
	}
	advance(30)
	if bar.background != normal {
		t.Fatal("warning did not fade back to the normal background")
	}
	advance(30)
	if bar.background != warning {
		t.Fatal("warning did not repeat")
	}
	h.SetMaxOxygenCapacity()
	if bar.background != normal {
		t.Fatal("warning persisted after refilling oxygen")
	}
}

func TestEmptyOxygenWarning(t *testing.T) {
	bar := NewProgressbar(0, 0, 100, 20, 0, 120, false)
	h := &Hud{oxygenBar: bar}
	normal := bar.background
	for i := 0; i < 30; i++ {
		h.Update()
	}
	if bar.background == normal || bar.percentage != 0 {
		t.Fatal("empty oxygen bar should keep pulsing without draining further")
	}
}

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
