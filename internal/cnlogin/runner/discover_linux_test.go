// SPDX-License-Identifier: GPL-3.0-or-later

//go:build linux

package runner

import (
	"os"
	"path/filepath"
	"testing"
)

// No game or executable is run; each 'proton' here is an empty file.
func TestProtonSystemDirectoryAndAliases(t *testing.T) {
	base := t.TempDir()
	mk := func(p string) string {
		if err := os.MkdirAll(p, 0755); err != nil {
			t.Fatal(err)
		}
		bin := filepath.Join(p, "proton")
		if err := os.WriteFile(bin, nil, 0755); err != nil {
			t.Fatal(err)
		}
		return bin
	}
	home := filepath.Join(base, "home/player")
	userTools := filepath.Join(home, ".local/share/Steam/compatibilitytools.d")
	if err := os.MkdirAll(userTools, 0755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(base, "usr/share/steam/compatibilitytools.d/proton-cachyos-native")
	bin := mk(target)
	if _, err := (Proton{Path: bin, CompatData: filepath.Join(home, "isolated")}).resolve(); err != nil {
		t.Fatal(err)
	}
	
	t.Run("only-under-mock-system-root", func(t *testing.T) {
		if got := findProtonsIn(home, filepath.Dir(target)); len(got) != 1 || got[0] != bin {
			t.Errorf("system tool missing: %v", got)
		}
	})
	if err := os.Symlink(target, filepath.Join(userTools, "proton-cachyos-native")); err != nil {
		t.Fatal(err)
	}
	t.Run("symlink-in-user-tools", func(t *testing.T) {
		if _, err := findProtonIn(home); err != nil {
			t.Errorf("user symlink not discovered: %v", err)
		}
	})
	t.Run("real-user-directory-control", func(t *testing.T) {
		expected := mk(filepath.Join(userTools, "DW-Proton Latest"))
		if got, err := findProtonIn(home); got != expected || err != nil {
			t.Fatal(got, err)
		}
	})
	t.Run("aliased-steam-root", func(t *testing.T) {
		if err := os.MkdirAll(filepath.Join(home, ".steam"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Dir(userTools), filepath.Join(home, ".steam/steam")); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, path := range findProtonsIn(home, filepath.Dir(target)) {
			p, err := filepath.EvalSymlinks(path)
			if err != nil {
				t.Fatal(err)
			}
			if seen[p] {
				t.Errorf("same runner listed twice: %s", filepath.Base(filepath.Dir(p)))
			}
			seen[p] = true
		}
	})
}
