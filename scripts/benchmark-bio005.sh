#!/usr/bin/env bash
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
out="$(realpath -m "${1:?output directory required}")"
mkdir -p "$out"
tmp="$(mktemp -d)"
labels=(release pre005b phase01 before-opt current)
refs=(9173d58ba5cffff5ce002e363e6481209677774e 4ce4457c91e0053353b9168825b88ae07af26b88 2b0c9f720137d1ecd60282d29643966871526ca1 6bf8b35f96772bf74a65d6555a3ebf5955cd6b0f "$(git -C "$root" rev-parse HEAD)")
cleanup() {
  for label in "${labels[@]}"; do git -C "$root" worktree remove --force "$tmp/$label" >/dev/null 2>&1 || true; done
  rm -rf "$tmp"
}
trap cleanup EXIT
export GOMAXPROCS=1
{
  go version
  uname -a
  lscpu
  printf 'GOMAXPROCS=1 seed=42 synthetic=320x75 floor=5 repeats=3 benchtime=80ms\n'
  for i in "${!labels[@]}"; do printf '%s=%s\n' "${labels[i]}" "${refs[i]}"; done
} | tee "$out/environment.txt"
for i in "${!labels[@]}"; do
  label="${labels[i]}"
  dir="$tmp/$label"
  git -C "$root" worktree add --detach "$dir" "${refs[i]}"
  cp "$root/scripts/benchmark-bio005.go.txt" "$dir/zz_bio005_benchmark_test.go"
  # v3.5.0 has neither a theme selector nor the double-width map API.
  if [[ "$label" == release ]]; then
    cat >> "$dir/zz_bio005_benchmark_test.go" <<'GO'
func bio005Themes() []string {return []string{"classic"}}
func bio005Scales() []int {return []int{1}}
func bio005Configure(m *Model, theme string, scale int) {}
func bio005Map(m Model,w,h,scale int) string {return m.renderMap(w,h)}
GO
  else
    cat >> "$dir/zz_bio005_benchmark_test.go" <<'GO'
func bio005Themes() []string {return []string{"classic","dark-fantasy"}}
func bio005Scales() []int {return []int{1,2}}
func bio005Configure(m *Model, theme string, scale int) {
	m.Theme=ThemeClassic
	if theme=="dark-fantasy" {m.Theme=ThemeDarkFantasy}
	m.Symbols=SymbolUnicode
	m.MapScale=MapScaleOne
	if scale==2 {m.MapScale=MapScaleTwo}
}
func bio005Map(m Model,w,h,scale int) string {return m.renderDungeonMap(w,h,scale)}
GO
  fi
  (cd "$dir"; go test -c -o "$tmp/$label.test" .)
done

# Require identical bytes for both map and complete View before timing.
for label in before-opt current; do
  (cd "$tmp/$label"; "$tmp/$label.test" -test.run='^TestBIO005FrameParity$' -test.v) | tee "$out/$label-frames.txt"
  grep '^BIO005-FRAME ' "$out/$label-frames.txt" | sort > "$out/$label-frame-hashes.txt"
  test "$(wc -l < "$out/$label-frame-hashes.txt")" -eq 128
done
diff -u "$out/before-opt-frame-hashes.txt" "$out/current-frame-hashes.txt"

# Alternate version order; never compare samples from different runners.
for round in 1 2 3; do
  order=(release pre005b phase01 before-opt current)
  if (( round % 2 == 0 )); then order=(current before-opt phase01 pre005b release); fi
  for label in "${order[@]}"; do
    (cd "$tmp/$label"; "$tmp/$label.test" -test.run='^$' -test.bench='^BenchmarkBIO005$' -test.benchmem -test.benchtime=80ms -test.count=1 -test.cpu=1) | tee "$out/$label-$round.txt"
  done
done
python3 "$root/scripts/benchmark-bio005-summary.py" "$out"

# Separate diagnostic profiles, not mixed into timed comparison samples.
for spec in rgb/map rgb/view 16/view; do
  profile="${spec%/*}"
  scope="${spec#*/}"
  name="$profile-$scope"
  (cd "$tmp/current"; "$tmp/current.test" -test.run='^$' -test.bench="^BenchmarkBIO005$/^$profile$/^dark-fantasy$/^320x75$/^full$/^$scope-2x$" -test.benchtime=2s -test.cpu=1 -test.cpuprofile="$out/$name.cpu" -test.memprofile="$out/$name.mem" -test.memprofilerate=4096) | tee "$out/$name-profile.txt"
  grep -q '^BenchmarkBIO005/' "$out/$name-profile.txt"
  go tool pprof -top -nodecount=30 "$tmp/current.test" "$out/$name.cpu" > "$out/$name-cpu-top.txt"
  go tool pprof -top -alloc_space -nodecount=30 "$tmp/current.test" "$out/$name.mem" > "$out/$name-alloc-top.txt"
done
