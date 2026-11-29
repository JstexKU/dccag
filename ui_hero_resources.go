package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

type heroResource struct {
	label        string
	value, limit int
	marker       string
	color        lipgloss.Color
}

func (r heroResource) number() string {
	return fmt.Sprintf("%d/%d%s", r.value, r.limit, r.marker)
}

func (r heroResource) render(width, maxBar int, styles *ThemeStyles) string {
	number := lipgloss.NewStyle().Foreground(r.color).Render(r.number())
	prefix := r.label + " "
	bar := min(maxBar, width-terminalCellWidth(prefix+number)-3)
	if bar >= 2 {
		return prefix + renderBar(r.value, r.limit, bar, r.color, styles.BarEmpty) + " " + number
	}
	return prefix + number
}

func heroResources(h *Hero, s *ThemeStyles) [4]heroResource {
	hp := heroResource{"HP", h.HP, h.MaxHP, "", s.HPColor}
	if h.IsDead || h.IsDowned || h.LostInAbyss {
		hp.color = s.DangerColor
	} else if h.MaxHP > 0 && h.HP <= h.MaxHP/4 {
		hp.marker, hp.color = "!", s.DangerColor
	}
	st := heroResource{"ST", h.Stress, stressHeartAttack, "", s.StressColor}
	if h.Stress >= stressHeartAttack {
		st.marker, st.color = "!!", s.DangerColor
	} else if h.Stress >= stressBreakingPoint {
		st.marker, st.color = "!", s.StressColor
	}
	return [4]heroResource{
		hp, {"MP", h.MP, h.MaxMP, "", s.MPColor}, st,
		{"XP", h.Exp, max(1, h.NextLevelExp()), "", s.ExperienceColor},
	}
}

func heroEffectCount(h *Hero) int {
	n := 0
	for _, present := range []bool{
		h.ReviveCooldown > 0, h.PoisonTurns > 0, h.ChilledTurns > 0,
		h.Affliction != "" && h.Affliction != AfflictionNone, h.IsGuarding, h.IsBerserk,
		h.IsStealthed, h.IsCharged, h.IsAura, h.ExpElixirPct > 0,
	} {
		if present {
			n++
		}
	}
	return n
}
