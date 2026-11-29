package main

// FrameBudget describes outer dimensions, including borders. It is a pure
// planning contract; renderers will consume it in UX-004.02 and .03.
type FrameBudget struct {
	Width, Height int
	TooSmall bool
	Mode LayoutMode
	HeaderRows, TargetRows, ControlRows int
	MapRows, LogRows, PartyRows int
	MapColumns, ContextColumns int
}

const (
	minFrameWidth = 40
	minFrameHeight = 24
	minMapRows = 6
	minLogRows = 4 // two borders, title, one entry
)

// planFrameBudget never inflates the reported terminal dimensions. Unknown
// dimensions are treated as unavailable, not as a fictitious usable viewport.
// requestedPartyRows is the desired outer height of the full party block.
func planFrameBudget(width, height int, combat bool, requestedPartyRows int) FrameBudget {
	b := FrameBudget{Width: max(0, width), Height: max(0, height)}
	if b.Width < minFrameWidth || b.Height < minFrameHeight {
		b.TooSmall = true
		// A single row can carry the exit hint; with no cells nothing fits.
		if b.Width > 0 && b.Height > 0 {
			b.ControlRows = 1
		}
		return b
	}
	b.Mode = detectLayout(b.Width, b.Height)
	b.HeaderRows = 1
	b.ControlRows = 2
	if combat {
		b.TargetRows = 2
	}
	b.MapRows = minMapRows
	b.LogRows = minLogRows
	remaining := b.Height - b.HeaderRows - b.ControlRows - b.TargetRows - b.MapRows - b.LogRows
	b.PartyRows = min(max(0, requestedPartyRows), remaining)
	remaining -= b.PartyRows
	// Grow the log modestly when space permits, then give the map the rest.
	b.LogRows += min(4, remaining/3)
	remaining -= b.LogRows - minLogRows
	b.MapRows += remaining
	b.MapColumns = b.Width
	if b.Mode == LayoutLandscape && b.Width >= 80 {
		b.ContextColumns = min(40, max(24, b.Width/4))
		b.MapColumns -= b.ContextColumns
	}
	return b
}
