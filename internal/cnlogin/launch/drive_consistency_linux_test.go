// SPDX-License-Identifier: GPL-3.0-or-later

//go:build linux

package launch

import (
	"github.com/nerv-base/Oddward/internal/cnlogin/winepath"
	"os"
	"path/filepath"
	"testing"
)

func TestAutoRootUsesMappedDataDrive(t *testing.T) {
	base := t.TempDir()
	prefix := filepath.Join(base, "prefix")
	dos := filepath.Join(prefix, "dosdevices")
	other := filepath.Join(base, "other")
	games := filepath.Join(base, "games")
	root := filepath.Join(games, "NTE")
	for _, d := range []string{dos, filepath.Join(prefix, "drive_c"), other, root} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range map[string]string{"d:": games, "z:": other} {
		if err := os.Symlink(v, filepath.Join(dos, k)); err != nil {
			t.Fatal(err)
		}
	}
	win, err := winepath.HostToWindows(prefix, root)
	if err != nil || win != `D:\NTE` {
		t.Fatal(win, err)
	}
	explicit, err := ResolveWindowsRoot(root, prefix, win)
	if err != nil || explicit != win {
		t.Fatal(explicit, err)
	}
	t.Logf("shared mapper and explicit path agree: %s", explicit)
	auto, err := ResolveWindowsRoot(root, prefix, "")
	if err != nil || auto != win {
		t.Errorf("automatic path: got %q (%v), want %q", auto, err, win)
	}
}

func TestBridgeCannotFallBackAcrossPrefixes(t *testing.T) {
	f := newLinuxInstall(t)
	b := t.TempDir()
	if err := os.MkdirAll(filepath.Join(b, "drive_c"), 0755); err != nil {
		t.Fatal(err)
	}
	raw := `C:\Neverness To Everness\NTELauncher\WPGameClientSDK_64.dll`
	inA, err := resolveBridgePath(f.root, f.prefix, raw)
	if err != nil || inA != f.bridge {
		t.Fatal(inA, err)
	}
	inB, err := winepath.WindowsToHost(b, raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(inB); !os.IsNotExist(err) {
		t.Fatal("invalid fixture: bridge must not exist in B")
	}
	if got, err := resolveBridgePath(f.root, b, raw); err == nil {
		t.Errorf("selected B has no bridge; preflight accepted A's file: %v", got == inA)
	}
}
