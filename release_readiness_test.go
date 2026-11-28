package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReplayBaselineIsReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "replay_golden.txt")
	if err := compareReplayGolden(path, "candidate"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing baseline must fail: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("comparison unexpectedly created the baseline")
	}
	if err := os.WriteFile(path, []byte("approved"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := compareReplayGolden(path, "candidate"); err == nil {
		t.Fatal("different result must fail comparison")
	}
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != "approved" {
		t.Fatalf("baseline was modified: %q, %v", raw, err)
	}
	if err := compareReplayGolden(path, "approved"); err != nil {
		t.Fatal(err)
	}
	if err := compareReplayGolden(filepath.Dir(path), "candidate"); err == nil {
		t.Fatal("unreadable baseline must fail")
	}
}

func TestDisplayVersionPrefix(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })
	for _, tc := range []struct{ raw, want string }{
		{"3.4.1", "v3.4.1"},
		{"v3.4.1", "v3.4.1"},
		{"v0.0.0-ci", "v0.0.0-ci"},
		{"v4.0.0-rc.1", "v4.0.0-rc.1"},
	} {
		version = tc.raw
		if got := displayVersion(); got != tc.want {
			t.Errorf("displayVersion(%q) = %q; want %q", tc.raw, got, tc.want)
		}
	}
}
