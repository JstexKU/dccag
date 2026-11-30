package main

// TerminalState contains presentation and input-navigation state, not the
// expedition's rules, resources, or progress. It is embedded by value so a
// Bubble Tea model update preserves the existing copy semantics.
type TerminalState struct {
	Theme             ThemeID
	ThemeDirty        bool
	LightBackground   bool // resolved terminal background for this session; not saved
	Symbols           SymbolProfile
	TermWidth         int
	TermHeight        int
	CameraPos         Point
	MapScale          MapScale
	CombatOverview    bool
	StatsScroll       int
	CharIndex         int
	LogScroll         int // retained raw events after the reading anchor
	LogLine           int // wrapped lines after the anchor within its group
	LogOverview       bool
	LogReading        bool
	CodexTab          int
	TacticsSel        int
	LibraryState      LibraryState
	Creator           CreatorState
	MenuConfirmRemove bool
}

func newTerminalState() TerminalState {
	return TerminalState{TermWidth: 120, TermHeight: 36}
}

// terminalStateForRestart retains the viewport size but resets transient
// presentation state for the new expedition.
func (s TerminalState) terminalStateForRestart(camera Point) TerminalState {
	return TerminalState{
		Theme: s.Theme,
		ThemeDirty: s.ThemeDirty,
		LightBackground: s.LightBackground,
		Symbols: s.Symbols,
		TermWidth: s.TermWidth,
		TermHeight: s.TermHeight,
		CameraPos: camera,
		MapScale: s.MapScale,
	}
}
