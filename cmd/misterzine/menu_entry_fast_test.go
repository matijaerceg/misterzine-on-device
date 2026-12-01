//go:build linux

package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestQuickStartHelperPreservesRBFAndFallsBack(t *testing.T) {
	card := t.TempDir()
	app := filepath.Join(card, "misterzine")
	if err := os.Mkdir(app, 0755); err != nil {
		t.Fatal(err)
	}
	if err := ensureQuickStartFiles(app); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(app, quickStartScript)
	body, err := os.ReadFile(script)
	if err != nil {
		t.Fatal(err)
	}
	// Run the installed shell logic on the test card. The fake Main prints
	// its arguments, so the RBF and inner MGL must each remain one argument.
	for path, data := range map[string]string{
		script:                           strings.ReplaceAll(string(body), "/media/fat", card),
		filepath.Join(app, "misterzine"): "#!/bin/sh\n[ \"$1 $2 $MISTERZINE_MENU_SELECTED\" = 'launcher start 1' ] && [ -z \"$STOP_LAUNCH\" ]\n",
		filepath.Join(card, "MiSTer"):    "#!/bin/sh\nprintf '%s\\n' \"$@\"\n",
	} {
		if err := os.WriteFile(path, []byte(data), 0755); err != nil {
			t.Fatal(err)
		}
	}
	rbf := filepath.Join(card, "menu.rbf")
	outer := filepath.Join(card, filepath.Base(menuMGL()))
	foreign := filepath.Join(card, "foreign.mgl")
	otherRBF := filepath.Join(card, "other.rbf")
	for _, path := range []string{rbf, outer, foreign, otherRBF} {
		if err := os.WriteFile(path, nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(rbf, xml, want string) {
		t.Helper()
		out, err := exec.Command(script, rbf, xml).CombinedOutput()
		if err != nil || string(out) != want {
			t.Fatalf("dispatch %q %q got %q (%v), want %q", rbf, xml, out, err, want)
		}
	}
	inner := filepath.Join(app, quickStartInner)
	run(rbf, outer, rbf+"\n"+inner+"\n")
	run("menu.rbf", filepath.Base(outer), "menu.rbf\n"+inner+"\n")
	run(rbf, foreign, rbf+"\n")
	run(otherRBF, outer, otherRBF+"\n")
	run(rbf, "", rbf+"\n")
	t.Setenv("STOP_LAUNCH", "1")
	run(rbf, outer, rbf+"\n")
	t.Setenv("STOP_LAUNCH", "")
	if err := os.Remove(inner); err != nil {
		t.Fatal(err)
	}
	run(rbf, outer, rbf+"\n")
}

func TestQuickStartFilesAreStableAndExecutable(t *testing.T) {
	app := t.TempDir()
	if err := ensureQuickStartFiles(app); err != nil {
		t.Fatal(err)
	}
	inner, script := filepath.Join(app, quickStartInner), filepath.Join(app, quickStartScript)
	if b, err := os.ReadFile(inner); err != nil || string(b) != mglBody {
		t.Fatalf("inner MGL = %q, %v", b, err)
	}
	original := make(map[string]os.FileInfo)
	for _, f := range []string{inner, script} {
		st, err := os.Stat(f)
		if err != nil {
			t.Fatal(err)
		}
		original[f] = st
	}
	if original[script].Mode()&0111 == 0 {
		t.Fatal("dispatch script not executable")
	}
	if err := ensureQuickStartFiles(app); err != nil {
		t.Fatal(err)
	}
	for f, st := range original {
		after, err := os.Stat(f)
		if err != nil || !os.SameFile(st, after) || st.ModTime() != after.ModTime() {
			t.Fatalf("%s changed on repeat setup", f)
		}
	}
	if err := os.Chmod(script, 0644); err != nil {
		t.Fatal(err)
	}
	if err := ensureQuickStartFiles(app); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(script); err != nil || st.Mode()&0111 == 0 {
		t.Fatalf("did not repair non-executable helper (%v)", err)
	}
}

func TestSelectionChangeWhileOpeningCommandFIFO(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "MiSTer_cmd")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	reader, err := os.OpenFile(fifo, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	old := mainCmdFIFO
	mainCmdFIFO = fifo
	defer func() { mainCmdFIFO = old }()
	checks := 0
	err = sendMainCmdWhile("load_core unwanted.mgl", func() bool { checks++; return checks == 1 })
	if err != errHandoffCanceled {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if b, err := io.ReadAll(reader); err != nil || len(b) != 0 {
		t.Fatalf("unexpected FIFO contents %q, %v", b, err)
	}
}
func TestInstalledMenuEntryUsesOnlyPreparedPrimary(t *testing.T) {
	for _, tc := range []struct {
		name string
		ini  string
		alt  int
		fast bool
	}{
		{"stock opt-in", "[MiSTer]\n" + quickStartBlock, 0, true},
		{"ordinary setup", "[MiSTer]\n", 0, false},
		{"alternate INI", "[MiSTer]\n" + quickStartBlock, 1, false},
		{"custom menu Main", "[Menu]\nmain=special-main\n" + quickStartBlock, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			card, app := t.TempDir(), t.TempDir()
			ini := filepath.Join(card, "MiSTer.ini")
			if err := os.WriteFile(ini, []byte(tc.ini), 0644); err != nil {
				t.Fatal(err)
			}
			body := installedMenuEntry(ini, tc.alt, app)
			found := strings.Contains(body, "<setname>"+quickStartName+"</setname>")
			if found != tc.fast || !found && body != mglBody {
				t.Fatalf("unexpected entry: %s", body)
			}
			if fileExists(filepath.Join(app, quickStartScript)) != tc.fast {
				t.Fatal("unexpected helper state")
			}
			if tc.fast && installedMenuEntry(ini, 0, filepath.Join(card, "missing", "dir")) != mglBody {
				t.Fatal("shortcut selected without its helper files")
			}
		})
	}
}
func TestQuickStartMarkerMustComeFromOurMenuFile(t *testing.T) {
	card := t.TempDir()
	name := "MisterZine Arcade.mgl"
	entry := filepath.Join(card, name)
	game := filepath.Join(card, "other.mgl")
	for _, path := range []string{entry, game} {
		if err := os.WriteFile(path, []byte("<setname>MZQuickStart</setname>"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		path string
		want bool
	}{{entry, true}, {name, true}, {game, false}, {"missing.mgl", false}, {"", false}} {
		args := []byte("MiSTer\x00menu.rbf\x00" + tc.path + "\x00")
		if got := mainOpenedEntry(args, card, entry); got != tc.want {
			t.Fatalf("Main XML %q: got %v, want %v", tc.path, got, tc.want)
		}
	}
}
