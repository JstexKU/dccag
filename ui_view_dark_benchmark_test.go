package main

import "testing"

func BenchmarkViewDarkFantasy(b *testing.B) {
	benchmarkViewFrames(b, func(m *Model) { m.Theme = ThemeDarkFantasy })
}

func TestBenchmarkViewFixtures(t *testing.T) {
	for _, scenario := range []string{"dungeon", "combat", "town"} {
		m := benchmarkViewModel(t, scenario, 120, 40)
		if m.View() == "" {
			t.Fatalf("%s: empty view", scenario)
		}
	}
}

func BenchmarkViewASCII(b *testing.B) {
	benchmarkViewFrames(b, func(m *Model) { m.Symbols = SymbolASCII })
}

func BenchmarkViewDarkFantasyASCII(b *testing.B) {
	benchmarkViewFrames(b, func(m *Model) {
		m.Theme = ThemeDarkFantasy
		m.Symbols = SymbolASCII
	})
}
