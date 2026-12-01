package main

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ============================================================
// ОТРИСОВКА КАРТЫ ГОРОДА
// ============================================================

// townGlyph — один символ карты вместе со стилем; соседние одинаковые символы
// склеиваются в один вызов lipgloss, чтобы кадр рисовался быстро.
type townGlyph struct {
	r      rune
	fg, bg uint8
	bold   bool
}

// townStyleCache кэширует стили плиток города. Не потокобезопасен: используется только
// из Update/View основного цикла Bubble Tea, параллельных обращений к нему нет.
var townStyleCache = map[[3]uint8]lipgloss.Style{}

func townStyle(g townGlyph) lipgloss.Style {
	key := [3]uint8{g.fg, g.bg, 0}
	if g.bold {
		key[2] = 1
	}
	if st, ok := townStyleCache[key]; ok {
		return st
	}
	st := lipgloss.NewStyle()
	if g.fg != 0 {
		st = st.Foreground(lipgloss.Color(strconv.Itoa(int(g.fg))))
	}
	if g.bg != 0 {
		st = st.Background(lipgloss.Color(strconv.Itoa(int(g.bg))))
	}
	if g.bold {
		st = st.Bold(true)
	}
	townStyleCache[key] = st
	return st
}

// townSignKeys — ключи словаря с подписями зданий на вывесках.
var townSignKeys = map[TownPhase]string{
	TownPhaseSellLoot:   "town.sign.market",
	TownPhaseMagistrate: "town.sign.magistrate",
	TownPhaseChurch:     "town.sign.church",
	TownPhaseTavern:     "town.sign.tavern",
	TownPhaseGuild:      "town.sign.guild",
	TownPhaseSmithy:     "town.sign.smithy",
	TownPhaseTannery:    "town.sign.tannery",
	TownPhaseAlchemist:  "town.sign.alchemist",
	TownPhaseDepart:     "town.sign.gate",
}

// townBuildingType — понятный тип здания, разделённый на 2 строки для читаемости.
// В словаре строки разделены символом перевода строки.
func (m Model) townBuildingType(b TownBuilding) (string, string) {
	key, ok := townSignKeys[b.Phase]
	if !ok {
		return "", ""
	}
	first, second, _ := strings.Cut(T(m.Lang, key), "\n")
	return first, second
}

// townPlaque — подпись на нижней табличке: уровень заведения или этаж у Врат.
func (m Model) townPlaque(b TownBuilding) string {
	level := 0
	switch b.Phase {
	case TownPhaseChurch:
		level = m.Legacy.ChurchLevel
	case TownPhaseTavern:
		level = m.Legacy.TavernLevel
	case TownPhaseSmithy:
		level = m.Legacy.SmithyLevel
	case TownPhaseTannery:
		level = m.Legacy.TanneryLevel
	case TownPhaseDepart:
		return T(m.Lang, "town.gate_floor", max(1, m.MaxFloor))
	}
	if level <= 0 {
		return ""
	}
	return T(m.Lang, "ui.level_short") + "." + strconv.Itoa(level)
}

// centerRunes центрирует текст в ширине w, обрезая длинные подписи многоточием.
func centerRunes(s string, w int) []rune {
	r := []rune(s)
	if len(r) > w {
		r = append(r[:w-1], '…')
	}
	pad := w - len(r)
	left := pad / 2
	out := make([]rune, 0, w)
	for i := 0; i < left; i++ {
		out = append(out, ' ')
	}
	out = append(out, r...)
	for len(out) < w {
		out = append(out, ' ')
	}
	return out
}

// renderTownMap рисует окно карты города размером viewW×viewH с центром на отряде.
func (m Model) renderTownMap(viewW, viewH int) string {
	return m.renderTownMapScaled(viewW,viewH,1)
}

func (m Model) renderTownMapScaled(viewW, viewH, scale int) string {
	t := m.Town
	if t == nil || viewW <= 0 || viewH <= 0 {
		return ""
	}
	vw, vh := min(viewW, t.W), min(viewH, t.H)
	startX := clampInt(m.TownPos.X-vw/2, 0, t.W-vw)
	startY := clampInt(m.TownPos.Y-vh/2, 0, t.H-vh)

	// Тексты вывесок: 3 слота (тип строка 1, тип строка 2, уровень/этаж)
	texts := make([][3][]rune, len(t.Buildings))
	for i, b := range t.Buildings {
		t1, t2 := m.townBuildingType(b)
		texts[i][0] = centerRunes(t1, townSignLen*scale)
		texts[i][1] = centerRunes(t2, townSignLen*scale)
		texts[i][2] = centerRunes(m.townPlaque(b), townSignLen*scale)
	}
	target := -1 // автопилот подсвечивает здание, к которому идёт отряд
	if !m.ManualMode {
		target = t.buildingFor(m.TownPhase)
	}

	var sb strings.Builder
	row := make([]townGlyph, viewW*scale)
	// Cache the ANSI wrappers only within this frame: themes, color
	// profiles and renderer settings can change between frames.
	affixes := make(map[townGlyph][2]string)
	for y := 0; y < viewH; y++ {
		if y > 0 {
			sb.WriteString("\n")
		}
		if y >= vh {
			sb.WriteString(strings.Repeat(" ", viewW*scale))
			continue
		}
		for x := 0; x < vw; x++ {
			p:=Point{startX+x,startY+y}
			g:=m.townGlyphAt(t,texts,target,p)
			row[x*scale]=g
			if scale==2 {
				c:=townRenderCell(t,p)
				g,second:=townScaleGlyphPair(t,c,p,g)
				switch {
				case p==m.TownPos || c.Door || g.r=='>' || g.r=='<':
					second.r=' '
				case c.Slot>0 && int(c.Bld)>=0 && int(c.Bld)<len(texts):
					line:=texts[c.Bld][c.Slot-1]
					i:=int(c.SlotX)*2
					if i+1<len(line) {g.r,second.r=line[i],line[i+1]}
				}
				row[x*scale],row[x*scale+1]=g,second
			}
		}
		for x := vw*scale; x < viewW*scale; x++ {
			row[x] = townGlyph{r: ' '}
		}

		// Склеиваем одинаковые по стилю символы.
		for i := 0; i < len(row); {
			g := row[i]
			key := g
			// Dark Fantasy has a separate party style. Preserve that
			// distinction even when the nominal palette values match.
			if key.r != '@' { key.r = 0 }
			wrappers, ok := affixes[key]
			if !ok {
				if g.fg != 0 || g.bg != 0 || g.bold {
					rendered := m.townMapStyle(g).Render("x")
					at := strings.LastIndex(rendered, "x")
					wrappers = [2]string{rendered[:at], rendered[at+1:]}
				}
				affixes[key] = wrappers
			}
			sb.WriteString(wrappers[0])
			j := i
			for j < len(row) && row[j].fg == g.fg && row[j].bg == g.bg && row[j].bold == g.bold {
				sb.WriteRune(m.townDisplaySymbol(row[j].r))
				j++
			}
			sb.WriteString(wrappers[1])
			i = j
		}
	}
	return sb.String()
}

func (m Model) townGlyphAt(t *TownMap, texts [][3][]rune, target int, p Point) townGlyph {
	if p == m.TownPos {
		return townGlyph{r: '@', fg: 226, bold: true}
	}
	c := townRenderCell(t,p)
	g := townSceneryGlyph(t, c, p)
	if c.Slot == 0 && int(c.Bld) >= 0 && int(c.Bld) < len(t.Buildings) {
		b := t.Buildings[c.Bld]
		g = townFacadeGlyph(b, c, p)
		// Use the two existing facade margins as a non-color target
		// bracket. Never overwrite a sign, door or traversable tile.
		if int(c.Bld) == target && c.Block && p.Y == b.Y+townSignRow1 {
			if p.X == b.X { g = townGlyph{r: '>', fg: 220, bold: true} }
			if p.X == b.X+b.W-1 { g = townGlyph{r: '<', fg: 220, bold: true} }
		}
	}

	if c.Slot != 0 && int(c.Bld) >= 0 && int(c.Bld) < len(texts) {
		line := texts[c.Bld][c.Slot-1]
		g.r = ' '
		if int(c.SlotX) < len(line) {
			g.r = line[c.SlotX]
		}
		switch {
		case (c.Slot == 1 || c.Slot == 2) && int(c.Bld) == target:
			g.fg, g.bg, g.bold = 16, 220, true // цель автопилота подсвечена
		case c.Slot == 1 || c.Slot == 2:
			g.fg, g.bg, g.bold = 255, 238, true
		default: // c.Slot == 3 (уровень/этаж)
			g.fg, g.bg = 244, 238
		}
	}
	return g
}

// Stretch horizontal structure rather than repeating every symbol.
func townScaleGlyphPair(t *TownMap,c TownCell,p Point,g townGlyph) (townGlyph,townGlyph) {
	a,b:=g,g
	if c.Slot!=0 {return a,b}
	right:=p.X==t.W-1
	if c.Bld>=0 && int(c.Bld)<len(t.Buildings) {
		building:=t.Buildings[c.Bld]
		center := building.X + building.W/2
		right = p.X >= center
		if building.Phase == TownPhaseDepart && (g.r == '┬' || g.r == '│') {
			// The doubled opening has its axis between columns. Place four
			// bars three columns apart and use the same columns for the joints.
			if g.r == '┬' {
				a.r, b.r = '─', '─'
			} else {
				a.r, b.r = ' ', ' '
			}
			switch p.X - center {
			case -2, 1:
				a.r = g.r
			case -1, 2:
				b.r = g.r
			}
			return a, b
		}
	}
	switch g.r {
	case '║','│','|':
		if right {a.r=' '} else {b.r=' '}
	case '╔','╚':
		b.r='═'
	case '╗','╝':
		a.r='═'
	case '└','┌':
		b.r='─'
	case '┘','┐':
		a.r='─'
	case '┴','┬':
		b.r='─'
		if right {a.r,b.r=b.r,a.r}
	case '╧','╠','╣','╡','╞':
		b.r='═'
		if right {a.r,b.r=b.r,a.r}
	case '/':
		a.r=' '
	case '\\':
		b.r=' '
	case '◘','□','o','%','X','*','┼','▲','
	}
	return a,b
}


// Gate signage belongs above the arch, never across the passage. Return
// a copy of the existing cell with a different display slot; collision,
// coordinates, Bld, Door and the generated TownCell are untouched.
func townRenderCell(t *TownMap,p Point) TownCell {
	c:=t.Cells[p.Y][p.X]
	if int(c.Bld)<0 || int(c.Bld)>=len(t.Buildings) {return c}
	b:=t.Buildings[c.Bld]
	if b.Phase!=TownPhaseDepart {return c}
	c.Slot,c.SlotX=0,0
	x,y:=p.X-b.X,p.Y-b.Y
	if x<townSignFrom || x>=townSignFrom+townSignLen {return c}
	switch y {
	case 0: c.Slot=3
	case 1: c.Slot=1
	case 2: c.Slot=2
	}
	if c.Slot!=0 {c.SlotX=uint8(x-townSignFrom)}
	return c
}
,'◉','†','♣':
		b.r=' '
		if c.Bld>=0 && int(c.Bld)<len(t.Buildings) && right && p.X>t.Buildings[c.Bld].X+t.Buildings[c.Bld].W/2 {a.r,b.r=b.r,a.r}
	}
	return a,b
}


// Gate signage belongs above the arch, never across the passage. Return
// a copy of the existing cell with a different display slot; collision,
// coordinates, Bld, Door and the generated TownCell are untouched.
func townRenderCell(t *TownMap,p Point) TownCell {
	c:=t.Cells[p.Y][p.X]
	if int(c.Bld)<0 || int(c.Bld)>=len(t.Buildings) {return c}
	b:=t.Buildings[c.Bld]
	if b.Phase!=TownPhaseDepart {return c}
	c.Slot,c.SlotX=0,0
	x,y:=p.X-b.X,p.Y-b.Y
	if x<townSignFrom || x>=townSignFrom+townSignLen {return c}
	switch y {
	case 0: c.Slot=3
	case 1: c.Slot=1
	case 2: c.Slot=2
	}
	if c.Slot!=0 {c.SlotX=uint8(x-townSignFrom)}
	return c
}
