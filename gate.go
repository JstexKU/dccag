package main

// ============================================================
// ВРАТА ПОДЗЕМЬЯ: ДВА ВИДА ВХОДА
// ============================================================
//
//  1. «Продолжить спуск» — на самый глубокий достигнутый этаж.
//  2. «Пройденный этаж» — на один из этажей выше: он заново заселяется небольшими
//     стаями монстров, подходящих этому этажу, и служит для набора опыта новичками.
//
// Автопилот выбирает вход сам (см. planDeparture), игрок — в карточке Врат.

const (
	gateModeMain   = 0
	gateModeFloors = 1
)

// GateFloorInfo — сведения о пройденном этаже для списка выбора.
type GateFloorInfo struct {
	Floor    int
	Biome    BiomeType
	RecLevel int
	Packs    int // живых стай, известных на этаже
	Explored int // % исследованного
}

// GateServiceState — карточка Врат подземелья.
type GateServiceState struct {
	Mode          int
	Cursor        int // 0 — продолжить спуск, 1 — пройденный этаж
	FloorCursor   int // выбранная строка списка этажей
	Floors        []GateFloorInfo
	Plan          departurePlan // рекомендация автопилота
	ActionSummary string
}

// floorStateExplored — процент исследованной (непроходимые клетки не считаются) части сохранённого этажа.
func floorStateExplored(fs *FloorState) int {
	if fs == nil {
		return 0
	}
	open, seen := 0, 0
	for y := range fs.Grid {
		for x, t := range fs.Grid[y] {
			if t == TileWall {
				continue
			}
			open++
			if y < len(fs.Explored) && x < len(fs.Explored[y]) && fs.Explored[y][x] {
				seen++
			}
		}
	}
	if open == 0 {
		return 0
	}
	return seen * 100 / open
}

func (m *Model) initGateScreen() {
	st := GateServiceState{Plan: m.planDeparture()}
	for _, f := range m.trainingFloors() {
		info := GateFloorInfo{Floor: f, Biome: getBiome(f).Name, RecLevel: recommendedLevel(f)}
		if fs, ok := m.VisitedFloors[f]; ok && fs != nil {
			for _, p := range fs.Packs {
				if p.LivingCount() > 0 {
					info.Packs++
				}
			}
			info.Explored = floorStateExplored(fs)
		}
		st.Floors = append(st.Floors, info)
	}

	switch {
	case st.Plan.Training:
		for i, fi := range st.Floors {
			if fi.Floor == st.Plan.Floor {
				st.FloorCursor = i
			}
		}
		st.Cursor = 1
	case len(st.Floors) > 0:
		st.FloorCursor = len(st.Floors) - 1
	}
	if !m.ManualMode {
		st.ActionSummary = T(m.Lang, st.Plan.Reason, st.Plan.Args...)
	}
	m.GateState = st
}

// departFromTown выводит отряд из города на этаж плана.
func (m *Model) departFromTown(plan departurePlan) {
	m.syncMaxFloor()
	for _, h := range m.Party {
		h.ReviveCooldown = 0
	}
	m.TownHistory = []string{}
	m.InTown = false
	m.TownWalking, m.TownVisit, m.TownLeaving = false, false, false
	m.PathHistory = []Point{}
	m.LoopDetectCount = 0

	m.TripStartMaxFloor = m.MaxFloor
	m.Floor = clampInt(plan.Floor, 1, max(1, m.MaxFloor))
	m.Training = plan.Training || (m.Floor < m.MaxFloor)
	m.initDungeonForFloor(m.Floor)

	if m.Training {
		m.repopulateTrainingFloor()
		m.saveCurrentFloorState()
		m.addEvent(logAccent, "gate.log.training", m.Floor)
		return
	}

	// Если отряд вернулся на максимальный этаж после отступления, а живых стай там не осталось — дозаселяем
	living := 0
	for _, p := range m.Packs {
		if p != nil && p.LivingCount() > 0 {
			living++
		}
	}
	if living == 0 {
		m.repopulateTrainingFloor()
		m.saveCurrentFloorState()
	}

	m.addEvent(logAccent, "town.log.depart")
}

// stepGateAuto — автопилот у Врат: выполняет решение planDeparture.
func (m *Model) stepGateAuto() {
	m.departFromTown(m.planDeparture())
}

// gateConfirm — подтверждение выбора в ручном режиме.
func (m *Model) gateConfirm() {
	st := &m.GateState
	switch st.Mode {
	case gateModeMain:
		if st.Cursor == 0 {
			m.departFromTown(departurePlan{Floor: max(1, m.MaxFloor)})
			return
		}
		if len(st.Floors) > 0 {
			st.Mode = gateModeFloors
		}
	case gateModeFloors:
		if st.FloorCursor >= 0 && st.FloorCursor < len(st.Floors) {
			m.departFromTown(departurePlan{Floor: st.Floors[st.FloorCursor].Floor, Training: true})
		}
	}
}
