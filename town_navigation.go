package main

import (
	"fmt"
	"strings"
)

// Navigation is presentation-only: the camera tracks the actual party
// position and hints use existing door coordinates. No pathfinding calls
// or target selection occur in View.
func townDirection(from, to Point) string {
	var direction string
	if to.X < from.X { direction += "←" } else if to.X > from.X { direction += "→" }
	if to.Y < from.Y { direction += "↑" } else if to.Y > from.Y { direction += "↓" }
	if direction == "" { return "@" }
	return direction
}

func (m Model) townNavigationName(b TownBuilding) string {
	key := townSignKeys[b.Phase]
	if key == "" { return "" }
	name := T(m.Lang,key)
	name = strings.ReplaceAll(name,"-\n","")
	return strings.ReplaceAll(name,"\n"," ")
}

func (m Model) townNavigationText() string {
	t := m.Town
	if t == nil { return "" }
	if !m.ManualMode {
		i := t.buildingFor(m.TownPhase)
		if i < 0 { return T(m.Lang,"town.nav.auto") }
		b := t.Buildings[i]
		return fmt.Sprintf("%s %s %s",T(m.Lang,"town.nav.target"),townDirection(m.TownPos,b.Door),m.townNavigationName(b))
	}
	for _,b := range t.Buildings {
		if m.TownPos == b.Front || m.TownPos == b.Door {
			return fmt.Sprintf("%s %s %s",T(m.Lang,"town.nav.entry"),townDirection(m.TownPos,b.Door),m.townNavigationName(b))
		}
	}
	return T(m.Lang,"town.nav.walk",string(m.symbolRune('▥','D')))
}

// One reserved row keeps navigation visible even when the destination
// is outside the map crop. Preserve a minimum of three terrain rows.
func (m Model) renderTownNavigationMap(width,height int) string {
	if height < 4 { return m.renderTownMap(width,height) }
	hint := m.themeStyles().Gold.Render(padRightTruncate(m.townNavigationText(),width))
	return hint+"\n"+m.renderTownMap(width,height-1)
}
