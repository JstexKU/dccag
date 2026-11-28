package main

import "testing"

// Тесты ветвей step.go, до которых не доходят эталонные забеги.

func newPlayingModel(t *testing.T) Model {
	t.Helper()
	seedRNG(3)
	m := initialModel()
	m.State = StatePlaying
	m.Training = false
	m.ManualMode = false
	return m
}

// Выход из зацикливания не должен засчитывать пройденный этаж.
func TestBreakLoopReturnsWithoutDescent(t *testing.T) {
	m := newPlayingModel(t)
	floor := m.Floor
	m.PathHistory = []Point{{1, 1}, {1, 2}}
	m.LoopDetectCount = loopAbortThreshold

	m.breakLoop()

	if m.Floor != floor || m.Stats.FloorsCleared != 0 {
		t.Errorf("этаж %d (ждали %d), пройдено %d", m.Floor, floor, m.Stats.FloorsCleared)
	}
	if !m.InTown {
		t.Error("отряд должен вернуться в город")
	}
	if len(m.PathHistory) != 0 || m.LoopDetectCount != 0 {
		t.Error("история пути и счётчик зацикливания должны сбрасываться")
	}
}

// Тренировка в автопилоте при зацикливании завершается возвратом в город.
func TestBreakLoopEndsTraining(t *testing.T) {
	m := newPlayingModel(t)
	m.Training = true
	floor := m.Floor

	m.breakLoop()

	if !m.InTown || m.Training {
		t.Errorf("InTown=%v Training=%v: ждали возврат в город и конец тренировки", m.InTown, m.Training)
	}
	if m.Stats.FloorsCleared != 0 || m.Floor < floor {
		t.Error("тренировка не должна засчитывать пройденные этажи")
	}
}

// При полной сумке сундук остаётся на месте и золото не выдаётся.
func TestFullBagLeavesChests(t *testing.T) {
	for _, tile := range []Tile{TileChest, TileTrappedChest} {
		m := newPlayingModel(t)
		m.Bag = make([]EquipItem, m.currentBagCapacity())
		at := Point{1, 1}
		m.Grid[at.Y][at.X] = tile
		gold := m.Gold

		var left bool
		if tile == TileChest {
			left = m.walkOnChest(at)
		} else {
			left = m.walkOnTrappedChest(at)
		}

		if left {
			t.Errorf("%q: отряд не должен покидать этаж", tile)
		}
		if m.Grid[at.Y][at.X] != tile || m.Gold != gold || m.Stats.ChestsOpened != 0 {
			t.Errorf("%q: сундук должен остаться закрытым при полной сумке", tile)
		}
	}
}

// Квест «Полная зачистка» не пускает вниз, пока на этаже живы стаи.
func TestStairsBlockedByPurgeQuest(t *testing.T) {
	m := newPlayingModel(t)
	m.CurrentQuest = AutoQuest{Type: QuestPurgeBiome}
	m.Packs[Point{2, 2}] = &MonsterPack{}
	floor := m.Floor

	if m.walkOnStairs(Point{3, 3}) {
		t.Error("спуск должен быть заблокирован")
	}
	if m.Floor != floor {
		t.Errorf("этаж изменился: %d -> %d", floor, m.Floor)
	}
}

// Каждая плитка с поведением имеет обработчик, а обычный пол — нет.
func TestTileHandlersTable(t *testing.T) {
	for _, tile := range []Tile{TileChest, TileTrappedChest, TileRelic, TileAltar, TileFountain,
		TileLore, TileBarrel, TileEvent, TileStairs} {
		if tileHandlers[tile] == nil {
			t.Errorf("у плитки %q нет обработчика", tile)
		}
	}
	if tileHandlers[TileFloor] != nil || tileHandlers[TileWall] != nil {
		t.Error("у пола и стены обработчика быть не должно")
	}
}

// Отсутствие пути — не переход на следующий этаж.
func TestMoveToSamePositionDoesNotDescend(t *testing.T) {
	m := newPlayingModel(t)
	floor, cleared := m.Floor, m.Stats.FloorsCleared
	m.moveTo(m.PartyPos)
	if m.Floor != floor || m.Stats.FloorsCleared != cleared || m.InTown {
		t.Fatal("standing still must not move the party to another floor or town")
	}
}

func TestEmergencyNavigationCannotBypassPurge(t *testing.T) {
	m := newPlayingModel(t)
	m.MapWidth, m.MapHeight = 5, 3
	m.Grid = [][]Tile{
		{TileWall, TileWall, TileWall, TileWall, TileWall},
		{TileWall, TileExit, TileFloor, TileStairs, TileWall},
		{TileWall, TileWall, TileWall, TileWall, TileWall},
	}
	m.Explored = [][]bool{
		make([]bool, 5), make([]bool, 5), make([]bool, 5),
	}
	m.PartyPos = Point{2, 1}
	m.Packs = map[Point]*MonsterPack{{3, 1}: {}}
	m.CurrentQuest = AutoQuest{Type: QuestPurgeBiome}
	m.LoopDetectCount = loopForceThreshold
	floor := m.Floor
	m.stepMove()
	if m.Floor != floor || m.Stats.FloorsCleared != 0 || m.PartyPos != (Point{1, 1}) {
		t.Fatal("emergency navigation must prefer the exit when purge blocks stairs")
	}
	m.stepMove()
	if !m.InTown || m.Floor != floor || m.CurrentQuest.Completed {
		t.Fatal("emergency retreat must not complete the purge or descend")
	}
}

func TestLastTravelDirection(t *testing.T) {
	m := newPlayingModel(t)
	m.PartyPos = Point{4, 3}
	m.PathHistory = []Point{{4, 5}, {4, 4}, {4, 3}, {4, 3}}
	if got := m.lastTravelDirection(); got != (Point{0, -1}) {
		t.Fatalf("direction = %v, want north", got)
	}
	m.PathHistory = append(m.PathHistory, Point{5, 3})
	if got := m.lastTravelDirection(); got != (Point{0, -1}) {
		t.Fatalf("unexecuted destination changed direction: %v", got)
	}
}

func TestEmergencyRouteUsesRealStairs(t *testing.T) {
	m := newPlayingModel(t)
	m.MapWidth, m.MapHeight = 5, 3
	m.Grid = [][]Tile{
		{TileWall, TileWall, TileWall, TileWall, TileWall},
		{TileWall, TileExit, TileFloor, TileStairs, TileWall},
		{TileWall, TileWall, TileWall, TileWall, TileWall},
	}
	m.Explored = [][]bool{make([]bool, 5), make([]bool, 5), make([]bool, 5)}
	m.PartyPos = Point{2, 1}
	m.Packs = make(map[Point]*MonsterPack)
	m.CurrentQuest = AutoQuest{Type: QuestReachFloor}
	m.LoopDetectCount = loopForceThreshold
	floor := m.Floor
	m.stepMove()
	if m.Floor != floor+1 || m.Stats.FloorsCleared != 1 || m.InTown {
		t.Fatal("reachable stairs must still permit normal progression")
	}
}

func TestEmergencyRouteMissingDoesNotDescend(t *testing.T) {
	m := newPlayingModel(t)
	m.MapWidth, m.MapHeight = 3, 3
	m.Grid = [][]Tile{
		{TileWall, TileWall, TileWall},
		{TileWall, TileFloor, TileWall},
		{TileWall, TileWall, TileWall},
	}
	m.Explored = [][]bool{make([]bool, 3), make([]bool, 3), make([]bool, 3)}
	m.PartyPos = Point{1, 1}
	m.Packs = make(map[Point]*MonsterPack)
	m.CurrentQuest = AutoQuest{Type: QuestReachFloor}
	m.LoopDetectCount = loopForceThreshold
	floor := m.Floor
	m.stepMove()
	if !m.InTown || m.Floor != floor || m.Stats.FloorsCleared != 0 {
		t.Fatal("missing route must not grant floor progression")
	}
}
