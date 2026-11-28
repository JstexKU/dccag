package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

// This guard covers the gameplay files that have been separated from terminal
// rendering. The project still uses one Go package, so imports alone would
// miss accesses to shared terminal style variables.
func TestEngineFilesDoNotDependOnTerminalRendering(t *testing.T) {
	files := []string{
		"affixes.go", "autopilot.go", "biomes.go", "combat.go",
		"combat_flee.go", "combat_turn.go", "dungeon_gen.go", "economy.go",
		"elixir.go", "enchant.go", "engine_action.go", "engine_log.go",
		"engine_tick.go", "events.go", "gate.go", "gear.go",
		"hero_blueprint.go", "leader.go", "loot.go", "manual.go",
		"militia.go", "model.go", "monsters.go", "party.go", "pathfinding.go",
		"quests.go", "rng.go", "roaming.go", "save.go", "step.go",
		"tactics.go", "telemetry.go", "tiles.go", "titles.go", "town.go",
		"town_alchemist.go", "town_church.go", "town_forge.go", "town_guild.go",
		"town_magistrate.go", "town_manual.go", "town_map.go", "town_market.go",
		"town_tavern.go", "town_walk.go", "training.go",
		"types_hero.go", "types_items.go", "types_lore.go", "types_monster.go",
		"types_world.go",
	}
	fset := token.NewFileSet()
	styles, err := parser.ParseFile(fset, "styles.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	terminalStyles := map[string]bool{}
	for _, decl := range styles.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			for _, name := range spec.(*ast.ValueSpec).Names {
				terminalStyles[name.Name] = true
			}
		}
	}
	if len(terminalStyles) == 0 {
		t.Fatal("terminal style guard has no styles to check")
	}
	for _, path := range files {
		t.Run(path, func(t *testing.T) {
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range f.Imports {
				p, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if strings.HasPrefix(p, "github.com/charmbracelet/") {
					t.Errorf("engine file imports terminal library %s", p)
				}
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && terminalStyles[id.Name] {
					t.Errorf("%s: terminal style %s used by engine", fset.Position(id.Pos()), id.Name)
				}
				return true
			})
		})
	}
}
