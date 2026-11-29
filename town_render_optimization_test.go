package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Frozen pre-optimization render loop, with the same visual data and styles.
func (m Model) renderTownMapBeforeOptimization(viewW, viewH int) string {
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
		texts[i][0] = centerRunes(t1, townSignLen)
		texts[i][1] = centerRunes(t2, townSignLen)
		texts[i][2] = centerRunes(m.townPlaque(b), townSignLen)
	}
	target := -1 // автопилот подсвечивает здание, к которому идёт отряд
	if !m.ManualMode {
		target = t.buildingFor(m.TownPhase)
	}

	var sb strings.Builder
	for y := 0; y < viewH; y++ {
		if y > 0 {
			sb.WriteString("\n")
		}
		if y >= vh {
			sb.WriteString(strings.Repeat(" ", viewW))
			continue
		}
		row := make([]townGlyph, 0, viewW)
		for x := 0; x < vw; x++ {
			row = append(row, m.townGlyphAt(t, texts, target, Point{startX + x, startY + y}))
		}
		for x := vw; x < viewW; x++ {
			row = append(row, townGlyph{r: ' '})
		}

		// Склеиваем одинаковые по стилю символы.
		for i := 0; i < len(row); {
			j := i
			var run strings.Builder
			for j < len(row) && row[j].fg == row[i].fg && row[j].bg == row[i].bg && row[j].bold == row[i].bold {
				run.WriteRune(m.townDisplaySymbol(row[j].r))
				j++
			}
			if row[i].fg == 0 && row[i].bg == 0 && !row[i].bold {
				sb.WriteString(run.String())
			} else {
				sb.WriteString(m.townMapStyle(row[i]).Render(run.String()))
			}
			i = j
		}
	}
	return sb.String()
}


func TestTownRenderOptimizationByteExact(t *testing.T) {
	m:=townRenderModel(t)
	r:=lipgloss.DefaultRenderer()
	old:=r.ColorProfile()
	t.Cleanup(func(){r.SetColorProfile(old)})
	for _,profile:=range []termenv.Profile{termenv.TrueColor,termenv.Ascii,termenv.ANSI256,termenv.ANSI,termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _,theme:=range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
			m.Theme=theme
			for _,lang:=range SupportedLanguages {
				m.Lang=lang
				for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
					m.Symbols=symbols
					for _,manual:=range []bool{false,true} {
						m.ManualMode=manual
						for i,b:=range m.Town.Buildings {
							m.TownPos=b.Front
							m.TownPhase=m.Town.Buildings[(i+1)%len(m.Town.Buildings)].Phase
							before:=fingerprint(*m)
							for _,size:=range [][2]int{{38,3},{40,12},{64,24},{90,44},{120,50}} {
								want:=m.renderTownMapBeforeOptimization(size[0],size[1])
								got:=m.renderTownMap(size[0],size[1])
								if got!=want {
									n:=0
									for n<min(len(got),len(want)) && got[n]==want[n] { n++ }
									t.Fatalf("%v/%s/%s/%s manual=%v building=%d size=%v: byte mismatch at %d; got %q want %q",profile,theme,lang,symbols,manual,i,size,n,got[n:min(n+70,len(got))],want[n:min(n+70,len(want))])
								}
							}
							if fingerprint(*m)!=before { t.Fatal("render mutated state") }
						}
					}
				}
			}
		}
	}
}
