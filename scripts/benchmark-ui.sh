#!/usr/bin/env bash
set -euo pipefail

# Same machine, seed, viewports, TrueColor profile and benchmark harness.
baseline=9173d58ba5cffff5ce002e363e6481209677774e
ux002=e4a05dfdcab3c72ef97fce5d3cdf9c5df4a086bb
out="$(realpath -m "${1:?output directory required}")"
root="$(git rev-parse --show-toplevel)"
mkdir -p "$out"
tmp="$(mktemp -d)"
cleanup() {
  git -C "$root" worktree remove --force "$tmp/baseline" >/dev/null 2>&1 || true
  git -C "$root" worktree remove --force "$tmp/ux002" >/dev/null 2>&1 || true
  rm -rf "$tmp"
}
trap cleanup EXIT
git -C "$root" worktree add --detach "$tmp/baseline" "$baseline"
cp "$root/ui_view_benchmark_test.go" "$tmp/baseline/ui_view_benchmark_test.go"
git -C "$root" worktree add --detach "$tmp/ux002" "$ux002"
cp "$root/ui_view_benchmark_test.go" "$tmp/ux002/ui_view_benchmark_test.go"

export GOMAXPROCS=1
{
  printf 'baseline=%s\nux002=%s\ncurrent=%s\n' "$baseline" "$ux002" "$(git -C "$root" rev-parse HEAD)"
  go version
  printf 'GOMAXPROCS=%s profile=TrueColor seed=42 language=EN\n' "$GOMAXPROCS"
} | tee "$out/environment.txt"
(
  cd "$tmp/baseline"
  go test -run '^$' -bench '^BenchmarkView$' -benchmem -benchtime=200ms -count=3 .
) | tee "$out/baseline.txt"
(
  cd "$tmp/ux002"
  go test -run '^
) | tee "$out/current.txt"
 -bench '^(BenchmarkView|BenchmarkViewDarkFantasy)
) | tee "$out/current.txt"
 -benchmem -benchtime=200ms -count=3 .
) | tee "$out/ux002.txt"
(
  cd "$root"
  go test -run '^
) | tee "$out/current.txt"
 -bench '^(BenchmarkView|BenchmarkViewDarkFantasy|BenchmarkViewASCII|BenchmarkViewDarkFantasyASCII)
) | tee "$out/current.txt"
 -benchmem -benchtime=200ms -count=3 .
) | tee "$out/current.txt"
