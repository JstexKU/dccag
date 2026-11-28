package main

import "testing"

// Reference implementations retained in tests to check BFS equivalence
// and compare allocations against the pre-optimization implementation.
func (m *Model) legacyEmergencyStep(targetTile Tile) (Point, bool) {
	totalCells := m.MapWidth * m.MapHeight
	visited := make([]bool, totalCells)
	cameFrom := make([]int, totalCells)
	for i := range cameFrom {
		cameFrom[i] = -1
	}

	startIdx := m.PartyPos.Y*m.MapWidth + m.PartyPos.X
	visited[startIdx] = true
	queue := []Point{m.PartyPos}
	dirs := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if curr != m.PartyPos && m.Grid[curr.Y][curr.X] == targetTile {
			currIdx := curr.Y*m.MapWidth + curr.X
			for cameFrom[currIdx] != startIdx && cameFrom[currIdx] != -1 {
				currIdx = cameFrom[currIdx]
			}
			return Point{X: currIdx % m.MapWidth, Y: currIdx / m.MapWidth}, true
		}

		for _, d := range dirs {
			nx := curr.X + d.X
			ny := curr.Y + d.Y
			if nx >= 0 && nx < m.MapWidth && ny >= 0 && ny < m.MapHeight {
				nIdx := ny*m.MapWidth + nx
				if !visited[nIdx] && m.Grid[ny][nx] != TileWall {
					visited[nIdx] = true
					cameFrom[nIdx] = curr.Y*m.MapWidth + curr.X
					queue = append(queue, Point{nx, ny})
				}
			}
		}
	}
	return m.PartyPos, false
}

func (m *Model) legacyDistanceToNearest(cond func(Point, Tile) bool) (int, bool) {
	if cond(m.PartyPos, m.Grid[m.PartyPos.Y][m.PartyPos.X]) {
		return 0, true
	}

	totalCells := m.MapWidth * m.MapHeight
	visited := make([]bool, totalCells)
	startIdx := m.PartyPos.Y*m.MapWidth + m.PartyPos.X
	visited[startIdx] = true

	type entry struct {
		p    Point
		dist int
	}
	queue := []entry{{m.PartyPos, 0}}
	dirs := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			nx := curr.p.X + d.X
			ny := curr.p.Y + d.Y
			if nx < 0 || nx >= m.MapWidth || ny < 0 || ny >= m.MapHeight {
				continue
			}
			idx := ny*m.MapWidth + nx
			if visited[idx] {
				continue
			}
			if m.Grid[ny][nx] == TileWall {
				continue
			}
			if m.Explored[ny][nx] && cond(Point{nx, ny}, m.Grid[ny][nx]) {
				return curr.dist + 1, true
			}
			visited[idx] = true
			queue = append(queue, entry{Point{nx, ny}, curr.dist + 1})
		}
	}
	return 0, false
}

func (m *Model) legacyNormalStep(searchDirs []Point, avoidMonsters bool, targetCondition func(Point, Tile) bool) (Point, bool) {
	totalCells := m.MapWidth * m.MapHeight
	visited := make([]bool, totalCells)
	cameFrom := make([]int, totalCells)
	for i := range cameFrom {
		cameFrom[i] = -1
	}

	startIdx := m.PartyPos.Y*m.MapWidth + m.PartyPos.X
	visited[startIdx] = true
	queue := []Point{m.PartyPos}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if curr != m.PartyPos && targetCondition(curr, m.Grid[curr.Y][curr.X]) {
			currIdx := curr.Y*m.MapWidth + curr.X
			for cameFrom[currIdx] != startIdx && cameFrom[currIdx] != -1 {
				currIdx = cameFrom[currIdx]
			}
			return Point{X: currIdx % m.MapWidth, Y: currIdx / m.MapWidth}, true
		}

		for _, d := range searchDirs {
			nx := curr.X + d.X
			ny := curr.Y + d.Y
			if nx >= 0 && nx < m.MapWidth && ny >= 0 && ny < m.MapHeight {
				nIdx := ny*m.MapWidth + nx
				if !visited[nIdx] && m.Grid[ny][nx] != TileWall {
					if m.Tactics.SkipTraps && m.Explored[ny][nx] && m.Grid[ny][nx] == TileTrappedChest && m.CurrentQuest.Type != QuestOpenChests {
						continue
					}
					if avoidMonsters && m.Explored[ny][nx] {
						if _, hasMob := m.Packs[Point{nx, ny}]; hasMob {
							continue
						}
					}
					visited[nIdx] = true
					cameFrom[nIdx] = curr.Y*m.MapWidth + curr.X
					queue = append(queue, Point{nx, ny})
				}
			}
		}
	}
	return m.PartyPos, false
}


func TestDungeonBFSMatchesLegacy(t *testing.T) {
	for _, floor := range []int{1, 5, 20} {
		m := initialModelWithRNG(newSessionRNG(int64(floor)), TownLegacy{}, nil)
		m.Floor = floor
		m.initDungeonForFloor(floor)
		for _, tile := range []Tile{TileStairs, TileExit, TileChest, TileFountain, TileTrappedChest} {
			target := func(_ Point, t Tile) bool { return t == tile }
			want, wantOK := m.legacyEmergencyStep(tile)
			got, gotOK := m.findEmergencyStep(tile)
			if got != want || gotOK != wantOK {
				t.Fatalf("floor %d tile %v: emergency got %v/%v want %v/%v", floor, tile, got, gotOK, want, wantOK)
			}
			wantDist, wantFound := m.legacyDistanceToNearest(target)
			gotDist, gotFound := m.distanceToNearest(target)
			if gotDist != wantDist || gotFound != wantFound {
				t.Fatalf("floor %d tile %v: distance got %d/%v want %d/%v", floor, tile, gotDist, gotFound, wantDist, wantFound)
			}
			for _, avoid := range []bool{false, true} {
				for _, dirs := range [][]Point{dungeonBFSDirections[:], {{1, 0}, {0, 1}, {0, -1}, {-1, 0}}} {
					want, wantOK = m.legacyNormalStep(dirs, avoid, target)
					got, gotOK = m.firstDungeonStep(dirs, true, avoid, target)
					if got != want || gotOK != wantOK {
						t.Fatalf("floor %d tile %v avoid %v: normal got %v/%v want %v/%v", floor, tile, avoid, got, gotOK, want, wantOK)
					}
				}
			}
		}
	}
}

func TestDungeonBFSObservesChangesAndEpochWrap(t *testing.T) {
	m := Model{
		MapWidth: 5, MapHeight: 3, PartyPos: Point{1, 1},
		Grid: [][]Tile{
			{TileWall, TileWall, TileWall, TileWall, TileWall},
			{TileWall, TileFloor, TileFloor, TileStairs, TileWall},
			{TileWall, TileWall, TileWall, TileWall, TileWall},
		},
		Explored: [][]bool{make([]bool, 5), {false, true, true, true, false}, make([]bool, 5)},
		Packs: make(map[Point]*MonsterPack),
	}
	target := func(_ Point, t Tile) bool { return t == TileStairs }
	check := func(avoid, found bool) {
		t.Helper()
		got, ok := m.firstDungeonStep(dungeonBFSDirections[:], true, avoid, target)
		if ok != found || (ok && got != (Point{2, 1})) {
			t.Fatalf("route got %v/%v, expected found=%v", got, ok, found)
		}
	}
	check(true, true)
	m.Packs[Point{2, 1}] = &MonsterPack{}
	check(true, false)
	check(false, true)
	delete(m.Packs, Point{2, 1})
	m.Grid[1][2] = TileWall
	check(false, false)
	m.Grid[1][2] = TileFloor
	m.pathScratch.epoch = ^uint32(0)
	check(true, true)
	if m.pathScratch.epoch != 1 {
		t.Fatal("epoch wrap must clear all visit markers")
	}
	m.Explored[1][3] = false
	if _, ok := m.distanceToNearest(target); ok {
		t.Fatal("unexplored target must not count")
	}
	m.Explored[1][3] = true
	if d, ok := m.distanceToNearest(target); !ok || d != 2 {
		t.Fatalf("expected distance 2, got %d/%v", d, ok)
	}
}

var benchmarkPoint Point
var benchmarkFound bool

func BenchmarkDungeonBFS(b *testing.B) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.Floor = 20
	m.initDungeonForFloor(20)
	b.Run("LegacyEmergency", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			benchmarkPoint, benchmarkFound = m.legacyEmergencyStep(TileStairs)
		}
	})
	b.Run("WorkspaceEmergency", func(b *testing.B) {
		m.findEmergencyStep(TileStairs)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			benchmarkPoint, benchmarkFound = m.findEmergencyStep(TileStairs)
		}
	})
}
