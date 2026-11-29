#!/usr/bin/env bash
set -euo pipefail
# UX-009 is the pre-redesign baseline; UX-010.03 isolates the optimization.
baseline=0296719435626c96e89811a5505f4a05b23f318e
preopt=d329849beb237fef85f7d5ec0ad7e4d5127742b8
root="$(git rev-parse --show-toplevel)"
out="$(realpath -m "${1:?output directory required}")"
mkdir -p "$out"
tmp="$(mktemp -d)"
cleanup() {
  git -C "$root" worktree remove --force "$tmp/baseline" >/dev/null 2>&1 || true
  git -C "$root" worktree remove --force "$tmp/preopt" >/dev/null 2>&1 || true
  rm -rf "$tmp"
}
trap cleanup EXIT
for name in baseline preopt; do
  git -C "$root" worktree add --detach "$tmp/$name" "${!name}"
  cp "$root/town_render_benchmark_test.go" "$tmp/$name/"
done
export GOMAXPROCS=1
{
  printf 'baseline=%s\npreopt=%s\ncurrent=%s\n' "$baseline" "$preopt" "$(git -C "$root" rev-parse HEAD)"
  go version
  uname -m
  lscpu | grep -m1 'Model name' || true
  printf 'GOMAXPROCS=1 profile=TrueColor seed=42 language=EN count=3 benchtime=200ms\n'
} | tee "$out/environment.txt"
for name in baseline preopt current; do
  dir="$tmp/$name"
  if [[ "$name" == current ]]; then dir="$root"; fi
  (
    cd "$dir"
    go test -run '^$' -bench '^BenchmarkTownMap$' -benchmem -benchtime=200ms -count=3 .
    go test -run '^$' -bench '^(BenchmarkView|BenchmarkViewDarkFantasy|BenchmarkViewASCII|BenchmarkViewDarkFantasyASCII)$/^town$' -benchmem -benchtime=200ms -count=3 .
  ) | tee "$out/$name.txt"
done
