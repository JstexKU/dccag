package main

// City scenery is a deterministic presentation of the existing map. In
// particular, paved glyphs are reserved for walkable cells, and decorative
// objects never replace an entrance or create a new obstacle.
func townSceneryGlyph(t *TownMap, c TownCell, p Point) townGlyph {
	g := townGlyph{r: c.R, fg: c.Color, bold: c.Bold}
	if c.Bld >= 0 || c.Door || c.Slot != 0 {
		return g
	}

	// Stone curtain walls, corner towers and regular battlements.
	if c.Block && c.R == '▓' {
		switch {
		case p.X == 0 && p.Y == 0:
			g.r = '╔'
		case p.X == t.W-1 && p.Y == 0:
			g.r = '╗'
		case p.X == 0 && p.Y == t.H-1:
			g.r = '╚'
		case p.X == t.W-1 && p.Y == t.H-1:
			g.r = '╝'
		case p.Y == 0 || p.Y == t.H-1:
			if p.X%4 == 0 { g.r = '▓' } else { g.r = '═' }
		case p.X == 0 || p.X == t.W-1:
			if p.Y%4 == 0 { g.r = '▓' } else { g.r = '║' }
		default:
			return g
		}
		g.fg = 246
		return g
	}

	// The gate forecourt is an ornamented section of the existing street,
	// not a wider walkable area. Use actual gate position for mirrored towns.
	if t.Gate >= 0 && t.Gate < len(t.Buildings) {
		gate := t.Buildings[t.Gate]
		if gate.Phase == TownPhaseDepart {
			dx, dy := absInt(p.X-gate.Front.X), p.Y-gate.Front.Y
			if !c.Block && (c.R == '░' || c.R == '▒') && dx <= 5 && dy >= 0 && dy <= 1 {
				g.r, g.fg = '▫', 250
				if (p.X+p.Y)%2 == 0 { g.r = '▪' }
				return g
			}
			// Lanterns and a low garden border lie beyond the existing
			// two-cell street. Preserve trees and flowers in the garden;
			// the two lantern positions are reserved visual accents.
			if c.Block && dy == 2 {
				if dx == 5 && (c.Grass || c.R == '♣' || c.R == '*') {
					return townGlyph{r: '†', fg: 220, bold: true}
				}
				if dx >= 2 && dx <= 4 && c.Grass {
					return townGlyph{r: '"', fg: 65}
				}
			}
		}
	}

	// Cobblestone joints form staggered rows anchored to world coordinates,
	// so the pattern does not move when the camera pans.
	if !c.Block && (c.R == '░' || c.R == '▒') {
		// Light stone texture is easier to see than isolated dots.
		// Staggered joints remain lower contrast than the stone itself.
		g.r, g.fg = '░', 249
		if (p.X+2*(p.Y%2))%4 == 0 {
			g.r, g.fg = '∙', 247
		}
		return g
	}
	// Both existing fountains retain their blocked cells and water color.
	if c.Block && c.R == '≈' {
		return townGlyph{r: '◉', fg: 109, bold: true}
	}
	// Keep every tree, but use foliage and flower colors that do not
	// compete with signs or the party. Thin only the visual grass tufts;
	// coordinate-based selection keeps the pattern stable under panning.
	if c.Block && c.R == '♣' {
		g.fg,g.bold=65,false
	} else if c.Block && c.R == '*' {
		g.fg,g.bold=180,false
		if (p.X+3*p.Y)%3!=0 {g=townGlyph{r:' '}}
	} else if c.Grass && c.R!=' ' {
		if (p.X+3*p.Y)%4!=0 {g=townGlyph{r:' '}} else {g.fg,g.bold=59,false}
	}
	return g
}
