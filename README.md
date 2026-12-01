<p align="center">
  <img src="assets/dccag-poster.png" alt="dccag — auto-roguelike" width="100%">
</p>

# dccag

**A terminal auto-roguelike about a party of adventurers exploring a dangerous, procedurally generated dungeon.**

Build a party, prepare it in the Capital, and send it deeper into the dungeon. By default, the expedition runs on autopilot: the party explores, fights, gathers loot, completes contracts, and returns to the Capital to recover and improve its equipment. You can also switch to manual control and take charge of movement and combat yourself.

dccag is written in Go and uses a keyboard-driven terminal interface.

## Gameplay

Each expedition connects two parts of the game:

- **The Capital.** A walkable town with a Market, Magistrate, Church, Tavern, Guild, Forge, Tannery, Alchemist and the Dungeon Gate. The party visits services, sells loot, hires companions, improves equipment and prepares for another descent.
- **The Dungeon.** Procedurally generated floors with different biomes, monster packs, bosses, events, quests, secrets, relics and lore. The deeper the party goes, the more dangerous the expedition becomes.

The default mode is an **auto-roguelike**: the party makes its own decisions and the run progresses automatically. Manual mode is available when you want direct control.

## Screenshots

Captured in the published [v3.6.0](https://github.com/JstexKU/dccag/releases/tag/v3.6.0) Linux build in Xfce Terminal at 120 × 40 cells.

![The Dungeon Gate stands between the Alchemist and Tavern, with five party cards below the Capital map.](assets/screenshots/v3.6.0/capital.png)

*The Capital. Walk through the Dungeon Gate to resume the expedition.*

![The Rotting Catacombs map shows dotted passages, solid walls, the party marker and the exit beside the exploration counters.](assets/screenshots/v3.6.0/exploration.png)

*Exploration. The party reveals passages in the Rotting Catacombs as it moves.*

![In manual combat, Agnes is highlighted as the active hero and a Plague Rat is selected in the enemy list.](assets/screenshots/v3.6.0/combat.png)

*Manual combat. Choose a target and see its HP, the active hero and the available commands.*

![Freya’s hero sheet uses ASCII borders and displays health, mana, stress, experience, abilities and equipment.](assets/screenshots/v3.6.0/hero-sheet.png)

*Hero sheet in Classic with ASCII symbols. Review a hero’s resources, abilities and gear.*

## Characters

- **7 playable races:** Human, Elf, Beastman, Olongr, Dwarf, Demonkin and Dragonkin.
- **10 classes**, with distinct combat roles, skills and synergies.
- Create a custom hero and save its blueprint for future parties.
- Recruit up to four companions for a custom leader.
- Heroes develop through experience, equipment, mutations, conditions and racial or class traits.

## Systems and features

- Procedural dungeon generation and multiple biomes.
- Party combat with roles, skills, status effects, monster affixes and roaming packs.
- Equipment with materials, bonuses, affixes and weapon enchantments.
- Legendary relics with active gameplay effects.
- Capital services, economy, crafting and party preparation.
- Guild contracts, quests, achievements and expedition statistics.
- Capital Library: discover and read lore that can unlock gameplay rewards.
- Adaptive terminal layouts for different window sizes.
- Russian, English and Belarusian interface, switchable in-game.
- Reproducible runs with a chosen random seed.

## Appearance

Classic is the default. Press `V` in the main menu to switch between Classic and Dark Fantasy. Both themes cover the user interface: the menu, main panel frames, headings, journal, party cards, resource indicators and shared dungeon-map objects use the selected palette. Biome terrain and monster colors remain distinct. Town services, gate, autopilot banners, city signs and party marker use the selected theme; character sheet, armory and party creator also use the selected palette. The codex, library, tactics, statistics and defeat screens also use the selected palette. City roof and terrain colors retain their original styling for now. Lip Gloss adapts colors to the terminal's detected profile (TrueColor, ANSI-256, ANSI-16 or no color). Automated tests cover the semantic palettes and reference contrast for Dark Fantasy on dark backgrounds and both themes on light backgrounds. Actual contrast depends on the terminal's own palette and transparency; the game does not force a background. No-color mode is independent of graphic symbols. `-symbols unicode` (default) preserves the original glyphs; `-symbols ascii` substitutes map graphics, frames, bars, arrows, icons and typographic punctuation with width-matched ASCII alternatives. Press `U` in the main menu to switch profiles. Both preserve localized letters (including Cyrillic), player names, colors, fog of war and map geometry. This is a graphics fallback, not an ASCII-only language mode. The option is session-only and does not modify game saves. For rendering performance, run **UI rendering benchmarks** manually in Actions or run `bash scripts/benchmark-ui.sh /tmp/dccag-ui-benchmark` in a clone containing the v3.5.0 and completed UX-002 baseline commits. It compares the same fixed-seed views under TrueColor, including both current symbol profiles; the ordinary Go CI remains unchanged. This workflow also runs the Linux binary in a 120×40 pseudo-terminal, exercises menu/creator/game and secondary screen navigation in both themes and both symbol profiles, including V/U toggles, and uploads raw ANSI transcripts for inspection. This is not a visual certification of a real terminal emulator.

Use `./dccag -theme dark-fantasy` or `./dccag -theme classic` to override the preference for one session. A menu change is saved on normal exit to `dccag/theme.txt` in the OS user configuration directory, independently of the game save. `-no-save` disables preference reads and writes. `-reset-save` does not remove appearance preferences.

The background variant is resolved once at startup (`-background auto`, default). If automatic detection is inaccurate in a multiplexer, terminal with transparency or a custom palette, use `./dccag -background light` or `./dccag -background dark`. Both themes have foreground palettes for light backgrounds; the original dark-background palettes are unchanged. The override is session-only and survives expedition restart without changing saves. Existing local selection highlights keep their paired colors, and no global background is painted. Actual contrast in custom ANSI palettes, biome terrain and translucent windows still requires visual verification.

## Screens and controls

The game is keyboard-driven. The on-screen hints show the controls available in the current screen.

| Key | Action |
| --- | --- |
| `M` | Toggle manual control mode |
| `Z` | Cycle map scale Auto / 1x / 2x while exploring (two terminal columns per tile at 2x; auto fits the whole world width, narrow terminals fall back to 1x) |
| `L` | Switch interface language |
| `B` | Open the Capital Library |
| `I` | Open the codex and bestiary |
| `T` | Open tactics |
| `E` | Open the armory |
| `S` | Open expedition statistics |
| `P` | Open the heroes window |
| `H` | Open the heroes window while manual combat controls use `P` for potions |
| Arrow keys | Move in the Capital or, in manual mode, through the dungeon |
| `A` | Basic attack in manual combat |
| `Space` | Use the hero's class skill in manual combat |
| `D` | Take a defensive stance in manual combat |
| `F` | Attempt to flee from combat |
| `←` / `→` | Select an enemy target in manual combat |

In manual mode, the player also moves through the Capital and chooses actions inside its buildings. Enter a building by walking through its door; use Esc to leave its service screen. In the dungeon, C starts a camp (when safe and off cooldown), X returns to town from an exit tile, and P opens the potion menu during a hero's turn. Use arrow keys to choose the recipient and 1–9 to select a potion. In paused autopilot mode, N advances a single step.

## Run

### Requirements

- A keyboard and a terminal at least 40 columns wide and 24 rows high for gameplay.
- Go 1.24 or newer to build from source. Downloaded release binaries run without Go.

### Build and start

```bash
git clone https://github.com/JstexKU/dccag.git
cd dccag
go build -o dccag .
./dccag
```

You can also run it directly without creating a binary:

```bash
go run .
```

For a reproducible fresh run, use the same game version, seed and tactics and disable profile loading:

```bash
./dccag -seed 42 -no-save
```

### Release binaries

Download the binary and `sha256sums.txt` from the same [release](https://github.com/JstexKU/dccag/releases).

| Platform | Binary | Verify the SHA256 hash |
| --- | --- | --- |
| Linux x86-64 or ARM64 | `dccag-linux-amd64` or `dccag-linux-arm64` | `sha256sum <binary>` |
| macOS Intel or Apple Silicon | `dccag-darwin-amd64` or `dccag-darwin-arm64` | `shasum -a 256 <binary>` |
| Windows x86-64 | `dccag-windows-amd64.exe` | `Get-FileHash .\dccag-windows-amd64.exe -Algorithm SHA256` in PowerShell |

Compare the hash against the entry for your binary in `sha256sums.txt`. On Linux and macOS, run `chmod +x <binary>` and then `./<binary>`. On Windows, open PowerShell in the download directory and run `.\dccag-windows-amd64.exe`. Run the same command with `-version` to confirm the installed version.

### Upgrade from v3.5.0

1. Close the game and copy your existing `dccag/save.json` and `save.json.bak`, if present, from the OS user configuration directory to a separate location.
2. Download and verify the new binary and run it from your terminal. The game reads the existing version-1 profile from the same configuration directory.
3. For an isolated smoke test, add `-seed 42 -no-save` to start a fresh run without loading or writing the profile.

If the screen reports a small viewport, enlarge the window or reduce the terminal font size. If Unicode art appears misaligned, try `-symbols ascii`. If foreground text is hard to read, match `-background light` or `-background dark` to your terminal background.

Pull requests and pushes to main run Go CI (dependency verification, vet, tests, race detector, benchmarks, and a Linux amd64 build with version/help smoke checks). The separate **Build Release Binaries** workflow runs on release tags or manually through Actions → Build Release Binaries → Run workflow. It builds the five targets, verifies the native Linux executable, and packages a checksum-verified bundle. Manual runs never publish releases; only a tag push can publish, after Go CI and all release builds pass. The published binary's version is injected from the tag. Run the full matrix manually for changes to dependencies, Go versions or platform-specific code and before a release when needed.

## Command-line options

| Option | Description |
| --- | --- |
| `-version` | Print the game version and exit |
| `-manual` | Start in manual control mode |
| `-seed <number>` | Use a specific nonzero seed for a reproducible run; 0 chooses a random seed |
| `-no-save` | Disable reading and writing the optional save file |
| `-reset-save` | Remove the save file and exit |
| `-report` | Write an expedition telemetry report to `dccag_report.json` on exit |
| `-theme <name>` | Override the theme with `classic` or `dark-fantasy` |
| `-symbols <profile>` | Choose `unicode` or `ascii` graphics |
| `-background <mode>` | Choose `auto`, `dark`, or `light` foreground colors for your terminal background |

With `-report`, telemetry aggregates expeditions in the current process (including the final expedition on exit). `max_floor_reached` is the deepest floor visited, including runs that end during training. `total_gold_spent` is gross recorded outflow, including retreat penalties and dungeon merchant purchases; the category breakdown sums to that total. `death_causes` uses stable identifiers rather than translated labels and excludes revived heroes. `flee_attempts` and `flee_successes` refer to regular escape attempts; forced combat retreats are counted separately in `emergency_retreats`. The report is replaced on each successful write; write failures are printed to stderr.

The save file is optional; it is used to carry persistent profile progress and custom hero data between sessions. The core game loop is an expedition-based roguelike and does not require a save file.

The profile is stored in `dccag/save.json` under the OS user configuration directory. A successful overwrite retains the previous valid profile as `save.json.bak`. Invalid or unsupported saves are not overwritten; errors are printed to standard error. To recover manually, close the game, move the damaged file aside, and copy the backup to `save.json`. The explicit `-reset-save` option removes the primary profile, leaving any backup intact. Avoid running multiple saving instances against the same profile simultaneously.

## Languages

The interface is available in:

- Russian
- English
- Belarusian

Use `L` to switch languages in-game.

## Development architecture

The current project is a single Go package with explicit internal boundaries:

- Gameplay rules, generation, navigation and economy live in the core files; logical input, timer transitions and journal entries are in `engine_action.go`, `engine_tick.go` and `engine_log.go`.
- Terminal rendering and key/timer adapters live in the UI files, including `ui_gate.go`, `ui_tactics.go`, `ui_town_input.go` and `ui_lifecycle.go`.
- `TerminalState` groups presentation state. The shared model still contains gameplay and UI state; this is not yet a separately importable engine package.
- `architecture_test.go` checks the designated core files for direct Charmbracelet imports and references to the terminal style globals. Shared model methods, character creator code, localized presentation data and town service state remain potential areas for further decoupling.

Run these checks locally before opening a pull request:

```bash
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
go test -run '^$' -bench '^BenchmarkDungeonBFS$' -benchmem
```

The committed replay baseline `testdata/replay_golden.txt` is read-only during testing. Missing, unreadable or different baselines fail the test. Review candidate output and update the file explicitly only for an intentional, verified gameplay change.

## Project

- **Repository:** [JstexKU/dccag](https://github.com/JstexKU/dccag)
- **Source version:** 3.5.0
- **Changelog:** [CHANGELOG.md](CHANGELOG.md)
- **Visual development roadmap (DCCAG-UX, Russian):** [docs/UX_ROADMAP.md](docs/UX_ROADMAP.md)

### CI for visual changes

Go tests, vet, dependency verification and build smoke remain mandatory. The race job checks an explicit presentation-only allowlist; unknown paths, engine/input/dependency/workflow changes, missing diff bases, release tags and manual runs require the full race suite. Dispatch **Go CI** manually before closing major UX stages and whenever a visual change introduces concurrency. A successful visual-only race job indicates classification, not a completed race run.
