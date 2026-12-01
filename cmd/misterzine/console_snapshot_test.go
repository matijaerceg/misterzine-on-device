//go:build linux

package main

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestBusyConsoleSnapshotDoesNotQueueOrBlock(t *testing.T) {
	root := t.TempDir()
	r, w := io.Pipe()
	defer r.Close()
	defer w.Close()
	lg := log.New(w, "", 0)
	done := make(chan struct{})
	go func() {
		// The first log write cannot finish until this test reads the pipe.
		for range 100 {
			logConsoleSnapshot(lg, root, "tty2")
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("snapshot held up the retry path")
	}
	read := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(r)
		read <- string(data)
	}()
	consoleScan.Lock() // the one accepted scan and its log write have finished
	consoleScan.Unlock()
	w.Close()
	if out := <-read; strings.Count(out, "after switch timeout") != 1 {
		t.Errorf("wanted one snapshot, got %q", out)
	}
}

func TestObservedCores(t *testing.T) {
	var got observedCores
	for _, s := range []string{"Pinedra Collection", "example game", "", "MENU", "MENU", "misterzine", "misterzine"} {
		got.observe(s)
	}
	if want := (observedCores{"example game", "MENU", "misterzine"}); !reflect.DeepEqual(got, want) {
		t.Fatalf("observed cores %q, want %q", got, want)
	}
}

func TestConsoleSnapshot(t *testing.T) {
	root := t.TempDir()
	write := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, path), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("uptime", "99.30 100.0\n")
	for _, p := range []string{"1", "2", "3", "4"} {
		if err := os.MkdirAll(filepath.Join(root, p, "fd"), 0755); err != nil {
			t.Fatal(err)
		}
		write(p+"/comm", "program"+p+"\n")
		write(p+"/maps", "")
	}
	for name, dev := range map[string]string{"1/fd/1": "tty0", "1/fd/2": "tty2", "3/fd/0": "tty1", "4/fd/3": "fb0"} {
		if err := os.Symlink("/dev/"+dev, filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	write("2/maps", "00000000-00100000 rw-s 00000000 00:01 42  /dev/fb0\n")
	write("3/maps", "00000000-00100000 rw-s 00000000 00:01 42  /data/dev/fb0\n")
	if err := os.Remove(filepath.Join(root, "1/maps")); err != nil {
		t.Fatal(err)
	}
	got := consoleSnapshot(root, "tty2")
	for _, s := range []string{"99.30s", `"program1"[1] tty0+tty2`, `"program2"[2] fb0`, `"program4"[4] fb0`, "1 processes partly unreadable"} {
		if !strings.Contains(got, s) {
			t.Errorf("snapshot %q missing %q", got, s)
		}
	}
	if strings.Contains(got, "program3") {
		t.Errorf("included a different terminal: %s", got)
	}
}
