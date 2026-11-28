#!/usr/bin/env bash
set -euo pipefail

# Same machine, seed, viewports, TrueColor profile and benchmark harness.
baseline=9173d58ba5cffff5ce002e363e6481209677774e
out="$(realpath -m "${1:?output directory required}")"
root="$(git rev-parse --show-toplevel)"
mkdir -p "$out"
tmp="$(mktemp -d)"
cleanup() {
  git -C "$root" worktree remove --force "$tmp/baseline" >/dev/null 2>&1 || true
  rm -rf "$tmp"
}
trap cleanup EXIT
git -C "$root" worktree add --detach "$tmp/baseline" "$baseline"
cp "$root/ui_view_benchmark_test.go" "$tmp/baseline/ui_view_benchmark_test.go"

export GOMAXPROCS=1
{
  printf 'baseline=%s\ncurrent=%s\n' "$baseline" "$(git -C "$root" rev-parse HEAD)"
  go version
  printf 'GOMAXPROCS=%s profile=TrueColor seed=42 language=EN\n' "$GOMAXPROCS"
} | tee "$out/environment.txt"
(
  cd "$tmp/baseline"
  go test -run '^$' -bench '^BenchmarkView$' -benchmem -benchtime=200ms -count=3 .
) | tee "$out/baseline.txt"
(
  cd "$root"
  go test -run '^$' -bench '^(BenchmarkView|BenchmarkViewDarkFantasy)$' -benchmem -benchtime=200ms -count=3 .
) | tee "$out/current.txt"
