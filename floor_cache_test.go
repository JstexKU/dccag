package main

import "testing"

func cacheTestModel(t *testing.T) Model {
	t.Helper()
	m := newPlayingModel(t)
	m.MapWidth, m.MapHeight = 5, 5
	m.Grid = [][]Tile{
		{TileWall, TileWall, TileWall, TileWall, TileWall},
		{TileWall, TileFloor, TileFloor, TileFloor, TileWall},
		{TileWall, TileFloor, TileExit, TileFloor, TileWall},
		{TileWall, TileFloor, TileFloor, TileStairs, TileWall},
		{TileWall, TileWall, TileWall, TileWall, TileWall},
	}
	m.Explored = make([][]bool, m.MapHeight)
	for y := range m.Explored {
		m.Explored[y] = make([]bool, m.MapWidth)
	}
	m.PartyPos = Point{1, 1}
	m.Packs = make(map[Point]*MonsterPack)
	return m
}

func TestFloorCacheIsolatesMutableState(t *testing.T) {
	m := cacheTestModel(t)
	pos := Point{3, 2}
	owner := m.Party[0]
	mob := &Monster{ID: 7, HP: 20, MaxHP: 30, PoisonTurns: 2, PoisonDmg: 3, PoisonBy: owner}
	pack := &MonsterPack{Members: []*Monster{mob}, Home: pos, Area: RoomArea{X: 1, Y: 1, W: 3, H: 3}, Chasing: true}
	m.Packs[pos] = pack
	m.Packs[Point{1, 3}] = &MonsterPack{Members: []*Monster{{IsDead: true}}}
	m.Grid[1][2] = TileChest
	m.Explored[1][2] = true
	m.saveCurrentFloorState()
	saved := m.VisitedFloors[m.Floor]

	mob.HP = 4
	mob.PoisonTurns = 0
	pack.Chasing = false
	delete(m.Packs, pos)
	m.Grid[1][2] = TileFloor
	m.Explored[1][2] = false

	cached := saved.Packs[pos]
	if len(saved.Packs) != 1 || cached == nil || cached == pack || cached.Members[0] == mob {
		t.Fatal("snapshot must contain its own live pack and monster")
	}
	if cached.Members[0].HP != 20 || cached.Members[0].PoisonTurns != 2 || !cached.Chasing ||
		cached.Home != pos || cached.Area != pack.Area || cached.Members[0].PoisonBy != owner {
		t.Fatal("snapshot lost monster state or poison owner")
	}
	if saved.Grid[1][2] != TileChest || !saved.Explored[1][2] {
		t.Fatal("snapshot lost grid or fog state")
	}

	m.restoreFloorState(saved)
	restored := m.Packs[pos]
	if restored == cached || restored.Members[0] == cached.Members[0] ||
		restored.Members[0].HP != 20 || restored.Members[0].PoisonBy != owner {
		t.Fatal("restored monster must be independent and preserve poison attribution")
	}
	restored.Members[0].HP = 1
	restored.Members[0].PoisonBy = nil
	restored.Chasing = false
	m.Grid[1][2] = TileFloor
	m.Explored[1][2] = false
	if cached.Members[0].HP != 20 || cached.Members[0].PoisonBy != owner || !cached.Chasing ||
		saved.Grid[1][2] != TileChest || !saved.Explored[1][2] {
		t.Fatal("restored state mutated the snapshot")
	}
}

func TestFloorCacheReentryAvoidsOccupiedFloor(t *testing.T) {
	m := cacheTestModel(t)
	m.Packs[Point{3, 2}] = &MonsterPack{Members: []*Monster{{HP: 10}}}
	m.saveCurrentFloorState()
	m.initDungeonForFloor(m.Floor)
	if m.PartyPos != (Point{2, 3}) {
		t.Fatalf("spawned at %v, expected next free neighbor", m.PartyPos)
	}
}

func TestFloorCacheReentryFallsBackToExit(t *testing.T) {
	m := cacheTestModel(t)
	for _, pos := range []Point{{3, 2}, {2, 3}, {1, 2}, {2, 1}} {
		m.Packs[pos] = &MonsterPack{Members: []*Monster{{HP: 10}}}
	}
	m.saveCurrentFloorState()
	m.initDungeonForFloor(m.Floor)
	if m.PartyPos != (Point{2, 2}) || m.Grid[m.PartyPos.Y][m.PartyPos.X] != TileExit {
		t.Fatalf("spawned at %v instead of the exit", m.PartyPos)
	}
	if _, occupied := m.Packs[m.PartyPos]; occupied {
		t.Fatal("spawned on a monster")
	}
}
