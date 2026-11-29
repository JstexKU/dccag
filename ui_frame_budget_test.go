package main

import "testing"

func TestFrameBudgetMinimum(t *testing.T) {
	b := planFrameBudget(40, 24, true, 24)
	if b.TooSmall || b.Width != 40 || b.Height != 24 ||
		b.HeaderRows != 1 || b.ControlRows != 2 || b.TargetRows != 1 ||
		b.MapRows != 6 || b.LogRows != 4 || b.PartyRows != 10 ||
		b.MapColumns != 40 || b.ContextColumns != 0 {
		t.Fatalf("unexpected minimum combat budget: %+v", b)
	}
	for _, size := range [][2]int{{39, 24}, {40, 23}, {1, 1}, {0, 24}, {40, 0}, {-1, -1}} {
		b := planFrameBudget(size[0], size[1], true, 24)
		if !b.TooSmall || b.Width != max(0, size[0]) || b.Height != max(0, size[1]) ||
			b.MapRows != 0 || b.LogRows != 0 || b.PartyRows != 0 || b.TargetRows != 0 ||
			b.ControlRows > b.Height || (b.Width == 0 && b.ControlRows != 0) {
			t.Fatalf("invalid small viewport %v: %+v", size, b)
		}
	}
}

func TestFrameBudgetConservation(t *testing.T) {
	for w := 40; w <= 240; w++ {
		for h := 24; h <= 110; h++ {
			for _, combat := range []bool{false, true} {
				for _, desired := range []int{-1, 0, 8, 24, 36, 1000} {
					b := planFrameBudget(w, h, combat, desired)
					rows := b.HeaderRows + b.TargetRows + b.ControlRows + b.MapRows + b.LogRows + b.PartyRows
					if b.TooSmall || b.Width != w || b.Height != h || rows != h ||
						b.MapColumns+b.ContextColumns != w || b.MapColumns < 40 ||
						b.MapRows < minMapRows || b.LogRows < minLogRows ||
						b.PartyRows < 0 || b.PartyRows > max(0, desired) ||
						b.ControlRows != 2 || (b.TargetRows == 1) != combat {
						t.Fatalf("invalid budget %dx%d combat=%v desired=%d: %+v", w, h, combat, desired, b)
					}
				}
			}
		}
	}
}

func TestFrameBudgetResize(t *testing.T) {
	first := planFrameBudget(120, 40, true, 8)
	for _, size := range [][2]int{{40, 24}, {60, 80}, {80, 24}, {60, 30}} {
		b := planFrameBudget(size[0], size[1], true, 24)
		if b.ControlRows != first.ControlRows || b.TargetRows != first.TargetRows {
			t.Fatalf("mandatory reservations lost: %+v", b)
		}
	}
	if got := planFrameBudget(120, 40, true, 8); got != first {
		t.Fatalf("resize plan not deterministic: %+v", got)
	}
}
