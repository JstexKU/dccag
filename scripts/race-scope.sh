#!/usr/bin/env bash
set -euo pipefail

# Only an explicit allowlist of presentation files may skip the long race
# suite. New/unknown paths, model/input changes, workflow changes, dependency
# changes, missing diff bases, tags and manual runs fail closed (full race).
# A file rename is considered as deletion + addition by the caller.
is_visual_path() {
  case "$1" in
    docs/*|README.md|ui_budgeted_body.go|ui_fixed_controls.go|ui_frame_budget.go|ui_layout.go|ui_view.go|ui_text.go|ui_map.go|ui_map_presentation.go|ui_symbols.go|ui_town_theme.go|ui_theme.go|ui_cards.go|ui_compact_party.go|ui_hero_resources.go|ui_journal.go|ui_log.go|ui_menu.go|ui_town.go|ui_town_shops.go|ui_shop_common.go|ui_town_service_preview.go|ui_church_preview.go|ui_tavern_preview.go|ui_guild_preview.go|ui_character.go|ui_library.go|ui_screens.go|ui_scroll_viewport.go|ui_secondary_viewport.go|ui_small_viewport.go|ui_combat_overview.go|ui_tactics.go|town_map_render.go|town_facades.go|town_scenery.go|town_navigation.go|town_facades_test.go|town_scenery_test.go|town_navigation_test.go|town_render_optimization_test.go|town_render_benchmark_test.go|ui_dungeon_terrain_test.go|ui_main_theme_test.go|ui_symbols_test.go|ui_theme_profiles_test.go|ui_theme_integration_test.go|i18n_ru.go|i18n_en.go|i18n_be.go)
      return 0 ;;
    *) return 1 ;;
  esac
}

# Reviewed synchronous town transaction modules receive targeted race coverage.
# Mixed gate input and unknown files still require full coverage.
is_scoped_path() {
  case "$1" in
    town_alchemist.go|ui_town_transaction.go|ui_town_input.go|ui_alchemist_preview_test.go|ui_town_transaction_test.go|ui_town_service_layout_test.go|ui_town_auto_service_test.go)
      return 0 ;;
    *) return 1 ;;
  esac
}

# Deliberately conservative textual guard: inspect added AND removed Go lines.
# Comments/strings may trigger full coverage too. This is not a semantic proof:
# indirect concurrency (e.g. a new call to an existing async helper) still
# requires reviewer escalation via a full manual workflow_dispatch.
has_concurrency_marker() {
  local pattern='(^|[^[:alnum:]_])(go|chan|select|sync|atomic|unsafe|time|context|Parallel|RunParallel|WaitGroup|Mutex|RWMutex|Once|Cond|Pool|AfterFunc|NewTimer|NewTicker|GOMAXPROCS|Batch|Sequence|Tick|Every|Cmd)([^[:alnum:]_]|$)|<-'
  [[ "$1" =~ $pattern ]]
}

# Return 0 for risky or unreadable diff, 1 for no matching changed line.
requires_full_diff() {
  local base="$1" head="$2" path="$3" patch line
  if ! patch="$(git diff --no-ext-diff --no-textconv --no-renames --unified=0 "$base" "$head" -- "$path")"; then
    return 0
  fi
  while IFS= read -r line; do
    case "$line" in
      'Binary files '*|'GIT binary patch'*) return 0 ;;
      '+++ '*|'--- '*) continue ;;
      +*|-*) if has_concurrency_marker "${line:1}"; then return 0; fi ;;
    esac
  done <<< "$patch"
  return 1
}

if [[ "${1:-}" == "--self-test" ]]; then
  for p in ui_map.go ui_budgeted_body.go town_facades.go docs/UX_ROADMAP.md i18n_ru.go ui_town_service_preview.go ui_church_preview.go ui_tavern_preview.go ui_guild_preview.go ui_dungeon_terrain_test.go ui_main_theme_test.go ui_symbols_test.go ui_theme_profiles_test.go ui_theme_integration_test.go; do
    is_visual_path "$p" || exit 1
  done
  for p in model.go update.go town_map.go terminal_state.go go.mod .github/workflows/ci.yml scripts/race-scope.sh ui_gate.go town_guild.go ui_unknown_preview.go new_engine.go combat.go; do
    if is_visual_path "$p"; then exit 1; fi
  done
  for p in town_alchemist.go ui_town_transaction.go ui_town_input.go ui_alchemist_preview_test.go; do
    is_scoped_path "$p" && ! is_visual_path "$p" || exit 1
  done
  for p in ui_gate.go model.go update.go party.go manual.go scripts/race-scope.sh ui_unknown_test.go; do
    if is_scoped_path "$p" || is_visual_path "$p"; then exit 1; fi
  done
  for line in 'go func() {}()' 'go worker()' 'ch := make(chan int)' '<-done' 'sync.Mutex{}' 'atomic.AddInt64(&n, 1)' 'time.AfterFunc(d, f)' 'tea.Batch(a,b)' 'select {' 't.Parallel()' 'b.RunParallel(worker)'; do
    has_concurrency_marker "$line" || exit 1
  done
  for line in 'return renderMap(m)' 'gold := 10' 'channelName := "HP"' 'selection := 1'; do
    if has_concurrency_marker "$line"; then exit 1; fi
  done
  exit 0
fi

# Input: event, ref, before/base SHA, after/head SHA.
event="$1"; ref="$2"; base="$3"; head="$4"
if [[ "$event" != pull_request && "$event" != push ]] || [[ "$ref" == refs/tags/* ]] || [[ -z "$base" || -z "$head" ]]; then
  echo "full"
  exit 0
fi
if ! git cat-file -e "$base^{commit}" 2>/dev/null || ! git cat-file -e "$head^{commit}" 2>/dev/null; then
  echo "full"
  exit 0
fi
tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT
if ! git diff --no-renames --name-only -z "$base" "$head" > "$tmp"; then
  echo "full"
  exit 0
fi
count=0
scope=visual
while IFS= read -r -d '' path; do
  count=$((count+1))
  if [[ "$path" == *.go ]] && requires_full_diff "$base" "$head" "$path"; then
    printf 'Full race: concurrency marker or unreadable diff in %s\n' "$path" >&2
    echo "full"
    exit 0
  fi
  if is_visual_path "$path"; then
    continue
  elif is_scoped_path "$path"; then
    scope=scoped
  else
    printf 'Full race: non-allowlisted path %s\n' "$path" >&2
    echo "full"
    exit 0
  fi
done < "$tmp"
if [[ "$count" -eq 0 ]]; then echo "full"; else echo "$scope"; fi
