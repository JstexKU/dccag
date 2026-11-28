package main

// bfsWorkspace belongs to one game session. It is scratch memory, not a floor
// snapshot or a path cache. Searches are sequential and never retain results
// between calls, so changes to fog, monsters, and tiles are observed immediately.
type bfsWorkspace struct {
	seen  []uint32
	first []int
	queue []int
	epoch uint32
}

func (m *Model) beginBFS() *bfsWorkspace {
	n := m.MapWidth * m.MapHeight
	if m.pathScratch == nil {
		m.pathScratch = &bfsWorkspace{}
	}
	w := m.pathScratch
	if len(w.seen) < n {
		w.seen = make([]uint32, n)
		w.first = make([]int, n)
		w.queue = make([]int, 0, n)
		w.epoch = 0
	}
	w.epoch++
	if w.epoch == 0 {
		clear(w.seen)
		w.epoch = 1
	}
	w.queue = w.queue[:0]
	start := m.PartyPos.Y*m.MapWidth + m.PartyPos.X
	w.seen[start] = w.epoch
	w.first[start] = start
	w.queue = append(w.queue, start)
	return w
}

var dungeonBFSDirections = [...]Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

// firstDungeonStep returns the first step of the shortest path. Keeping the
// first step for each discovered cell avoids a separate parent-chain walk.
// Emergency routes intentionally ignore fog, trap and monster restrictions.
func (m *Model) firstDungeonStep(dirs []Point, normal, avoidMonsters bool, target func(Point, Tile) bool) (Point, bool) {
	w := m.beginBFS()
	width, height := m.MapWidth, m.MapHeight
	start := w.queue[0]
	for head := 0; head < len(w.queue); head++ {
		idx := w.queue[head]
		x, y := idx%width, idx/width
		if idx != start && target(Point{x, y}, m.Grid[y][x]) {
			first := w.first[idx]
			return Point{first % width, first / width}, true
		}
		for _, d := range dirs {
			nx, ny := x+d.X, y+d.Y
			if nx < 0 || nx >= width || ny < 0 || ny >= height {
				continue
			}
			next := ny*width + nx
			if w.seen[next] == w.epoch || m.Grid[ny][nx] == TileWall {
				continue
			}
			if normal {
				if m.Tactics.SkipTraps && m.Explored[ny][nx] && m.Grid[ny][nx] == TileTrappedChest && m.CurrentQuest.Type != QuestOpenChests {
					continue
				}
				if avoidMonsters && m.Explored[ny][nx] {
					if _, occupied := m.Packs[Point{nx, ny}]; occupied {
						continue
					}
				}
			}
			w.seen[next] = w.epoch
			w.first[next] = w.first[idx]
			if idx == start {
				w.first[next] = next
			}
			w.queue = append(w.queue, next)
		}
	}
	return m.PartyPos, false
}

// nearestDungeonDistance preserves the old behavior: only explored targets
// count, but an unexplored walkable cell may be traversed.
func (m *Model) nearestDungeonDistance(target func(Point, Tile) bool) (int, bool) {
	if target(m.PartyPos, m.Grid[m.PartyPos.Y][m.PartyPos.X]) {
		return 0, true
	}
	w := m.beginBFS()
	width, height := m.MapWidth, m.MapHeight
	for head, distance := 0, 0; head < len(w.queue); distance++ {
		end := len(w.queue)
		for ; head < end; head++ {
			idx := w.queue[head]
			x, y := idx%width, idx/width
			for _, d := range dungeonBFSDirections {
				nx, ny := x+d.X, y+d.Y
				if nx < 0 || nx >= width || ny < 0 || ny >= height {
					continue
				}
				next := ny*width + nx
				tile := m.Grid[ny][nx]
				if w.seen[next] == w.epoch || tile == TileWall {
					continue
				}
				if m.Explored[ny][nx] && target(Point{nx, ny}, tile) {
					return distance + 1, true
				}
				w.seen[next] = w.epoch
				w.queue = append(w.queue, next)
			}
		}
	}
	return 0, false
}
