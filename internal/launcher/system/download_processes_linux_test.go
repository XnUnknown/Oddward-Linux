// SPDX-License-Identifier: GPL-3.0-or-later

//go:build linux

package system

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestObserveDownloadProcessesFromProc(t *testing.T) {
	root := t.TempDir()
	writeProc := func(pid, name string, data []byte) {
		t.Helper()
		dir := filepath.Join(root, pid)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeProc("100", "comm", []byte("HTGame.exe\n"))
	writeProc("200", "cmdline", []byte("C:\\Games\\NTELauncher\\NTEGame.exe\x00--flag\x00"))
	writeProc("300", "comm", []byte("bash\n"))
	if err := os.MkdirAll(filepath.Join(root, "not-a-pid"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := observeDownloadProcessesAt(context.Background(), root)
	if err != nil || !got.game || !got.official {
		t.Fatalf("processes = %+v, %v", got, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := observeDownloadProcessesAt(ctx, root); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled observation = %v", err)
	}
}

func TestProcessScanDistinguishesDocumentsFromExecutables(t *testing.T) {
	cases := []struct {
		name, comm, argv       string
		wantGame, wantOfficial bool
	}{
		{"wine-control", "wine64", "wine64\x00C:\\NTE\\HTGame.exe\x00", true, false},
		{"unrelated-control", "editor", "editor\x00/home/me/notes.md\x00", false, false},
		{"zombie", "HTGame.exe", "", false, false},
{"checksum-only", "sha256sum", "sha256sum\x00/mnt/games/HTGame.exe\x00", false, false},
		{"copy-only", "cp", "cp\x00/mnt/games/NTEGame.exe\x00/mnt/backup/\x00", false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			proc := t.TempDir()
			dir := filepath.Join(proc, "1001")
			if err := os.Mkdir(dir, 0755); err != nil {
				t.Fatal(err)
			}
			for name, data := range map[string]string{"comm": c.comm + "\n", "cmdline": c.argv} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if c.name=="zombie" { if err:=os.WriteFile(filepath.Join(dir,"stat"),[]byte("1001 (HTGame.exe) Z 1 1"),0644);err!=nil {t.Fatal(err)} }
p, err := observeDownloadProcessesAt(context.Background(), proc)
			if err != nil {
				t.Fatal(err)
			}
			if p.game != c.wantGame || p.official != c.wantOfficial {
				t.Errorf("%s treated as game=%v official=%v", c.comm, p.game, p.official)
			}
		})
	}
}
