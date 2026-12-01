//go:build linux

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestQuickStartConfigOwnershipAndScope(t *testing.T) {
	base := "[MiSTer]\nmain=MiSTer\n[CVS2 Pinedra]\nmain=MiSTer_CVS2"
	owned := base + "\n" + quickStartBlock
	for _, c := range []struct {
		name, data  string
		on, allowed bool
	}{
		{"eligible", base, false, true},
		{"owned", owned, true, true},
		{"windows", strings.ReplaceAll(owned, "\n", "\r\n"), true, true},
		{"unrelated later override", owned + "[Other]\nmain=External", true, true},
		{"user-owned identical key", base + "\n[MZQuickStart]\nmain=misterzine/menu-start.sh", false, false},
		{"edited owned block", strings.Replace(owned, "main=misterzine/menu-start.sh", "custom=1\nmain=misterzine/menu-start.sh", 1), false, false},
		{"duplicate", owned + "\n" + quickStartBlock, false, false},
		{"global replacement", "[MiSTer]\nmain=degauss/MiSTer_Degauss", false, false},
		{"menu replacement", base + "\n[MeNu]\nmain = another ; notes", false, false},
		{"inner replacement", base + "\n[misterzine]\nmain=another", false, false},
		{"wildcard replacement", base + "\n[MZQ*]\nmain=another", false, false},
		{"section alias", base + "\n[Other]\n+Menu\nmain=another", false, false},
		{"conditional replacement", base + "\n[video=640x480]\nmain=another", false, false},
		{"later global override", owned + "[MiSTer]\nmain=MiSTer", false, false},
		{"empty", "", false, false},
		{"binary", base + "\x00", false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			on, err := inspectQuickStartConfig([]byte(c.data))
			if on != c.on || (err == nil) != c.allowed {
				t.Errorf("on=%v err=%v", on, err)
			}
		})
	}
	path := filepath.Join(t.TempDir(), "MiSTer.ini")
	if _, err := quickStartConfig(path); err == nil {
		t.Fatal("missing INI accepted")
	}
	other := path + ".target"
	if err := os.WriteFile(other, []byte(owned), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, path); err != nil {
		t.Fatal(err)
	}
	if quickStartConfigured(path) {
		t.Fatal("followed linked INI")
	}
}
