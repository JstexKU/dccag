#!/usr/bin/env bash
set -euo pipefail
source_tree="$(cd "$1" && pwd)"
scratch="$(mktemp -d)"
trap 'rm -rf "$scratch"' EXIT
git -C "$source_tree" show HEAD:scripts/race-scope.sh > "$scratch/classifier.sh"
cd "$scratch"
git init -q
git config user.name 'Audit fixture'
git config user.email 'audit@example.invalid'
bash classifier.sh --self-test
echo 'self-test: PASS'
for path in ui_map.go ui_gate.go ui_town_input.go update.go; do
  git -C "$source_tree" show "HEAD:$path" > "$path"
done
git add .
git commit -qm base
base="$(git rev-parse HEAD)"
check() {
  local label="$1" expected="$2" actual
  shift 2
  actual="$(bash classifier.sh "$@" "$base" HEAD)"
  printf '%s: %s (expected %s)\n' "$label" "$actual" "$expected"
  [[ "$actual" == "$expected" ]]
}
add_goroutine() {
  python - "$@" <<'PYTHON'
import sys
from pathlib import Path
path, signature = sys.argv[1:]
p = Path(path)
text = p.read_text()
assert text.count(signature) == 1
p.write_text(text.replace(signature, signature + "\n\tgo func() {}()", 1))
PYTHON
}
commit() { git add .; git commit -qm "$1"; }
printf '\n// Audit presentation fixture\n' >> ui_map.go
commit visual
check 'Visual file' visual pull_request refs/pull/1/merge
printf '\n// Audit input fixture\n' >> ui_town_input.go
commit scoped
check 'Visual + scoped files' scoped pull_request refs/pull/1/merge
printf '\n// Audit fixture, unknown file\npackage main\n' > new_engine.go
commit unknown
check 'Visual + scoped + unknown' full pull_request refs/pull/1/merge
git checkout -q --detach "$base"
python - <<'PY'
from pathlib import Path
p = Path('ui_gate.go')
text = p.read_text()
assert 'case "enter", " ":' in text
p.write_text(text.replace('case "enter", " ":', 'case "enter":', 1))
PY
commit gate
check 'Gate confirmation change' full pull_request refs/pull/1/merge
git checkout -q --detach "$base"
add_goroutine update.go 'func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {'
commit concurrent
check 'Concurrent change in update.go' full pull_request refs/pull/1/merge
git checkout -q --detach "$base"
add_goroutine ui_town_input.go 'func (m *Model) handleAlchemistKey(key string) (tea.Cmd, bool) {'
commit scoped-concurrent
check 'Concurrent change in scoped path (current behavior)' scoped pull_request refs/pull/1/merge
git checkout -q --detach "$base"
add_goroutine ui_map.go 'func (m Model) renderMap(viewW, viewH int) string {'
commit visual-concurrent
check 'Concurrent change in visual path (current behavior)' visual pull_request refs/pull/1/merge
check 'Manual dispatch' full workflow_dispatch refs/heads/main
check 'Tag' full push refs/tags/v-audit
printf 'Missing base: '
bash classifier.sh pull_request refs/pull/1/merge '' HEAD
