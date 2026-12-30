// SPDX-License-Identifier: GPL-3.0-or-later

//go:build linux

package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// steamRoots are Steam data directories under the user's home, including the
// Flatpak Steam layout. They are searched for Proton builds in
// steamapps/common and compatibilitytools.d.
var steamRoots = []string{
	".steam/steam",
	".steam/root",
	".local/share/Steam",
	".var/app/com.valvesoftware.Steam/data/Steam",
}

// DiscoverProton returns the preferred installed runner.
func DiscoverProton() (string,error) {
 candidates,err:=DiscoverProtons()
 if err!=nil{return "",err}
 return candidates[0],nil
}

// DiscoverProtons returns every executable Proton entry point found in the
// common Steam locations, DW-Proton and classic Proton builds first.
func DiscoverProtons() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil, fmt.Errorf("%w: home directory unavailable", ErrProton)
	}
	if !filepath.IsAbs(home) {
		return nil, fmt.Errorf("%w: home directory must be absolute", ErrProton)
	}
	out := findProtonsIn(home, "/usr/share/steam/compatibilitytools.d", "/usr/local/share/steam/compatibilitytools.d")
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: no Proton installation found", ErrProton)
	}
	return out, nil
}

func findProtonIn(home string) (string, error) {
	if home == "" || !filepath.IsAbs(home) {
		return "", fmt.Errorf("%w: home directory must be absolute", ErrProton)
	}
	candidates := findProtonsIn(home)
	if len(candidates) == 0 {
		return "", fmt.Errorf("%w: no Proton installation found", ErrProton)
	}
	return candidates[0], nil
}

func findProtonsIn(home string, systemTools ...string) []string {
	var candidates []string
	for _, rel := range steamRoots {
		root := filepath.Join(home, rel)
		common := filepath.Join(root, "steamapps", "common")
		for _, dir := range protonDirs(common, true) {
			candidates = append(candidates, filepath.Join(common, dir, "proton"))
		}
		tools := filepath.Join(root, "compatibilitytools.d")
		for _, dir := range protonDirs(tools, false) {
			candidates = append(candidates, filepath.Join(tools, dir, "proton"))
		}
	}
	for _,tools:=range systemTools {
 for _,dir:=range protonDirs(tools,false){candidates=append(candidates,filepath.Join(tools,dir,"proton"))}
 }
 sort.SliceStable(candidates, func(i, j int) bool {
		pi, pj := protonPriority(candidates[i]), protonPriority(candidates[j])
		if pi != pj {
			return pi < pj
		}
		return candidates[i] < candidates[j]
	})
	seen := map[string]bool{}
	out := candidates[:0]
	for _, candidate := range candidates {
		canonical,err:=filepath.EvalSymlinks(candidate)
 if err!=nil || seen[canonical] {
			continue
		}
		seen[canonical] = true
		info, err := os.Stat(candidate)
		if err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
			out = append(out, candidate)
		}
	}
	return out
}

// protonPriority prefers DW-Proton builds, then Classic Proton builds, then
// any other compatibility tool.
func protonPriority(candidate string) int {
	base := filepath.Base(filepath.Dir(candidate))
	if strings.Contains(base, "DW-Proton") {
		return 0
	}
	if strings.HasPrefix(base, "Proton") {
		return 1
	}
	return 2
}

func protonDirs(dir string, requireProtonPrefix bool) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && entry.Type()&os.ModeSymlink==0 {
			continue
		}
		if requireProtonPrefix && !strings.HasPrefix(entry.Name(), "Proton") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names
}
