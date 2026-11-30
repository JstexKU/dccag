#!/usr/bin/env bash
set -euo pipefail

# Only an explicit allowlist of presentation files may skip the long race
# suite. New/unknown paths, model/input changes, workflow changes, dependency
# changes, missing diff bases, tags and manual runs fail closed (full race).
# A file rename is considered as deletion + addition by the caller.
is_visual_path() {
  case "$1" in
    docs/*|README.md|ui_budgeted_body.go|ui_fixed_controls.go|ui_frame_budget.go|ui_layout.go|ui_view.go|ui_text.go|ui_map.go|ui_map_presentation.go|ui_symbols.go|ui_town_theme.go|ui_theme.go|ui_cards.go|ui_compact_party.go|ui_hero_resources.go|ui_journal.go|ui_log.go|ui_menu.go|ui_town.go|ui_town_shops.go|ui_shop_common.go|ui_town_service_preview.go|ui_church_preview.go|ui_tavern_preview.go|ui_guild_preview.go|ui_character.go|ui_library.go|ui_screens.go|ui_scroll_viewport.go|ui_secondary_viewport.go|ui_small_viewport.go|ui_combat_overview.go|ui_tactics.go|town_map_render.go|town_facades.go|town_scenery.go|town_navigation.go|town_facades_test.go|town_scenery_test.go|town_navigation_test.go|town_render_optimization_test.go|town_render_benchmark_test.go|i18n_ru.go|i18n_en.go|i18n_be.go)
      return 0 ;;
    *) return 1 ;;
  esac
}

# Reviewed synchronous town transaction modules receive targeted race coverage.
# Mixed gate input and unknown files still require full coverage.
# A conservative diff guard escalates visible concurrency changes; review
# must still escalate indirect concurrency changes that have no such tokens.
is_scoped_path() {
  case "$1" in
    town_alchemist.go|ui_town_transaction.go|ui_town_input.go|ui_alchemist_preview_test.go|ui_town_transaction_test.go|ui_town_service_layout_test.go|ui_town_auto_service_test.go)
      return 0 ;;
    *) return 1 ;;
  esac
}

# Inspect added AND removed lines, not diff context. Overmatching comments
# or strings is intentional: it is safer than missing a concurrency edit.
has_concurrency_change() {
  local patch="$1"
  grep -E '^[+-]([^+-]|$)' <<< "$patch" |
    grep -E '(^|[^[:alnum:]_])(go|chan|select|sync|atomic|context|time|unsafe|WaitGroup|Mutex|RWMutex|Once|Cond|Pool|Timer|Ticker|AfterFunc|NewTimer|NewTicker|Lock|Unlock|RLock|RUnlock|GOMAXPROCS|Gosched|Close|Done|Add|Wait)([^[:alnum:]_]|$)|<-' >/dev/null
}

if [[ "${1:-}" == "--self-test" ]]; then
  for p in ui_map.go ui_budgeted_body.go town_facades.go docs/UX_ROADMAP.md i18n_ru.go ui_town_service_preview.go ui_church_preview.go ui_tavern_preview.go ui_guild_preview.go; do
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
  for line in '+go worker()' '- go worker()' '+c := make(chan int)' '+x <- value' '+mu.Lock()' '+time.AfterFunc(d, f)' '+atomic.AddInt64(&x, 1)' '+select {'; do
    has_concurrency_change "$line" || exit 1
  done
  for line in '+title := "New title"' '+style = style.Bold(true)' ' go worker()' '+++ b/go.go'; do
    if has_concurrency_change "$line"; then exit 1; fi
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
  if [[ "$path" == *.go ]] && { is_visual_path "$path" || is_scoped_path "$path"; }; then
    if ! patch="$(git diff --no-renames --no-ext-diff --no-textconv --unified=0 "$base" "$head" -- "$path")"; then
      echo "full"
      exit 0
    fi
    if has_concurrency_change "$patch"; then
      printf 'Full race: concurrency-related diff in %s\\n' "$path" >&2
      echo "full"
      exit 0
    fi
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
