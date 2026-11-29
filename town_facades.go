package main

// Render-only architectural facades. The original generated TownCells remain
// authoritative for movement, RNG, signs and collision; no map is regenerated.
// Each facade occupies the existing 13x9 footprint, including its single door
// at (6,8) and the three nine-cell render sign slots. The gate moves
// its labels to the lintel above the opening; simulation slots stay intact.
var townFacadeRows = map[TownPhase][townBldH]string{
	TownPhaseSellLoot: {
		`  /$\  /$\   `,
		` /===\/===\  `,
		`/===========\`,
		`║|:|:|:|:|:|║`,
		`│           │`,
		`│           │`,
		`│ □  □  □   │`,
		`│           │`,
		`└──┴──▥──┴──┘`,
	},
	TownPhaseMagistrate: {
		`  ▄▄▄▲▄▄▄▄   `,
		` ▄█████████▄ `,
		`╔═══════════╗`,
		`║ ║ ║ ║ ║ ║ ║`,
		`║▓         ▓║`,
		`║▓         ▓║`,
		`║▓◘   ║   ◘▓║`,
		`║▓         ▓║`,
		`╚═════▥═════╝`,
	},
	TownPhaseChurch: {
		`      ┼      `,
		`     /█\     `,
		`    /███\    `,
		`  ╔═╧═══╧═╗  `,
		` ║         ║ `,
		` ║         ║ `,
		` ║◘   ┼   ◘║ `,
		`▄║         ║▄`,
		`▄╚════▥════╝▄`,
	},
	TownPhaseTavern: {
		`  ▄▄   ▄▄    `,
		` /██\_/██\   `,
		`/██████████\ `,
		`║◘ ║ o ║ ◘ ║ `,
		`|\         /|`,
		`|/         \|`,
		`|\□   o   □/|`,
		`|/         \|`,
		`└─┴───▥───┴─┘`,
	},
	TownPhaseGuild: {
		`▄ ▄ ▄ X ▄ ▄ ▄`,
		`█████████████`,
		`║ ◘ ║ ║ ║ ◘ ║`,
		`╠═══════════╣`,
		`▓║         ║▓`,
		`▓║         ║▓`,
		`▓║X   ║   X║▓`,
		`▓║         ║▓`,
		`▓╚════▥════╝▓`,
	},
	TownPhaseSmithy: {
		`  ▓▓  ~      `,
		`  ▓▓ /██\    `,
		` /██/████\   `,
		`/██████████\ `,
		`▓│         │ `,
		`▓│         │ `,
		`▓│*   ▄   *│ `,
		`▓│         │ `,
		`▓└────▥────┘ `,
	},
	TownPhaseTannery: {
		`    /~\      `,
		`   /===\     `,
		`  /=====\▄▄  `,
		` /==========\`,
		`│           │`,
		`│           │`,
		`│ ~   ~   ~ │`,
		`│           │`,
		`└─┴───▥───┴─┘`,
	},
	TownPhaseAlchemist: {
		`      %      `,
		`    ▄███▄    `,
		`   /█████\   `,
		`  ╔═══════╗  `,
		` ║         ║ `,
		` ║         ║ `,
		` ║o   %   o║ `,
		` ║         ║ `,
		` ╚═╧══▥══╧═╝ `,
	},
	TownPhaseDepart: {
		`▄▄         ▄▄`,
		`▓║         ║▓`,
		`▓║         ║▓`,
		`▓▓╔═══════╗▓▓`,
		`▓▓║/┬┬┬┬┬\║▓▓`,
		`▓▓║ │││││ ║▓▓`,
		`▓▓║▒     ▒║▓▓`,
		`▓▓║░     ░║▓▓`,
		`▓▓╚═══▥═══╝▓▓`,
	},
}

var townFacades = buildTownFacades()

func buildTownFacades() map[TownPhase][townBldH][townBldW]rune {
	out := make(map[TownPhase][townBldH][townBldW]rune,len(townFacadeRows))
	for phase, rows := range townFacadeRows {
		var cells [townBldH][townBldW]rune
		for y,row := range rows {
			copy(cells[y][:],[]rune(row))
		}
		out[phase] = cells
	}
	return out
}

// Roof materials are deliberately muted 256-color foregrounds. The
// generated roof IDs remain unchanged for simulation and saved state.
func townRoofMaterial(b TownBuilding) uint8 {
	switch b.Phase {
	case TownPhaseSellLoot: return 137 // weathered canvas
	case TownPhaseMagistrate: return 103 // slate
	case TownPhaseChurch: return 249 // limestone
	case TownPhaseTavern: return 131 // clay tile
	case TownPhaseGuild: return 95 // dark red-brown
	case TownPhaseSmithy: return 101 // soot-stained roof
	case TownPhaseTannery: return 138 // leather and timber
	case TownPhaseAlchemist: return 65 // aged copper
	default: return 246 // stone
	}
}

// Distinguish roof materials, masonry and lit windows without filling
// the terminal background. All color changes are presentation-only.
func townFacadeGlyph(b TownBuilding, c TownCell, p Point) townGlyph {
	g := townGlyph{r:c.R,fg:c.Color,bold:c.Bold}
	facade,ok := townFacades[b.Phase]
	x,y := p.X-b.X,p.Y-b.Y
	if !ok || x<0 || x>=townBldW || y<0 || y>=townBldH { return g }
	g.r = facade[y][x]
	g.fg,g.bold = 250,false
	switch {
	case c.Door:
		g.r,g.fg,g.bold = '▥',229,true
	case g.r==' ':
		g.fg=0
	case g.r=='◘' || g.r=='□':
		g.fg=220
	case b.Phase==TownPhaseDepart:
		// Weathered masonry and iron, not the former purple window.
		switch g.r {
		case '▓','▄': g.fg=246
		case '▒','░': g.fg=240
		case '┬','│': g.fg=247
		default: g.fg=250
		}
	case g.r=='$' || g.r=='▲' || g.r=='┼' || g.r=='%' || g.r=='X' || g.r=='*' || g.r=='o':
		g.fg,g.bold=229,true
	case b.Phase==TownPhaseSmithy && g.r=='▓':
		g.fg=246 // stone chimney
	case y<=3 && (g.r=='█' || g.r=='▄' || g.r=='▓' || g.r=='/' || g.r=='\\' || g.r=='='):
		g.fg=townRoofMaterial(b)
	case b.Phase==TownPhaseSmithy && g.r=='~':
		g.fg=245
	case y>=4 && (g.r=='▓' || g.r=='▄'):
		g.fg=246
	case y>=4 && (g.r=='/' || g.r=='\\' || g.r=='|' || g.r=='│' || g.r=='─' || g.r=='┴' || g.r=='└' || g.r=='┘'):
		g.fg=180
	}
	return g
}
