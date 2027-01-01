package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandHomeTilde(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home directory")
	}
	if got := expandHome("~"); got != home {
		t.Errorf("expandHome(~) = %q, want %q", got, home)
	}
	want := filepath.Join(home, "Downloads", "mp3")
	if got := expandHome(defaultOutput); got != want {
		t.Errorf("expandHome(%q) = %q, want %q", defaultOutput, got, want)
	}
}

func TestExpandHomeLeavesOtherPaths(t *testing.T) {
	for _, path := range []string{"/tmp/mp3", "relative/mp3", "~other/mp3", ""} {
		if got := expandHome(path); got != path {
			t.Errorf("expandHome(%q) = %q, want unchanged", path, got)
		}
	}
}
