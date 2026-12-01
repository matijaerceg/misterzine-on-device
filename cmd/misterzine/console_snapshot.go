//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Main can rewrite CORENAME several times for one load. These are the last
// distinct names the watcher actually read, not a complete history of loads.
type observedCores []string

func (names *observedCores) observe(name string) {
	n := len(*names)
	if name == "" || (n > 0 && (*names)[n-1] == name) {
		return
	}
	if n == 3 {
		*names = (*names)[1:]
	}
	*names = append(*names, name)
}

// consoleSnapshot runs at the first switch timeout. A client can close its
// VT fd after setting KD_GRAPHICS; an idle getty can hold a tty fd. Neither
// this snapshot nor the absence of matches establishes screen ownership.
func consoleSnapshot(proc, tty string) string {
	uptime := "unknown"
	if b, err := os.ReadFile(filepath.Join(proc, "uptime")); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			uptime = f[0] + "s"
		}
	}
	entries, err := os.ReadDir(proc)
	if err != nil {
		return fmt.Sprintf("uptime %s; display clients unavailable", uptime)
	}
	var clients []string
	var extra, unreadable int
	for _, e := range entries {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		dir := filepath.Join(proc, e.Name())
		devices, complete := consoleReferences(dir, tty)
		if !complete {
			if _, err := os.Stat(dir); err == nil {
				unreadable++
			}
		}
		if len(devices) == 0 {
			continue
		}
		if len(clients) == 8 {
			extra++
			continue
		}
		name, _ := os.ReadFile(filepath.Join(dir, "comm"))
		clients = append(clients, fmt.Sprintf("%q[%s] %s", strings.TrimSpace(string(name)), e.Name(), strings.Join(devices, "+")))
	}
	if extra != 0 {
		clients = append(clients, fmt.Sprintf("+%d more", extra))
	}
	return fmt.Sprintf("uptime %s; observed tty0/%s/fb0 clients [%s], %d processes partly unreadable", uptime, tty, strings.Join(clients, ", "), unreadable)
}

func consoleReferences(proc, active string) ([]string, bool) {
	var tty0, tty, fb bool
	fds, err := os.ReadDir(filepath.Join(proc, "fd"))
	complete := err == nil
	for _, fd := range fds {
		path, err := os.Readlink(filepath.Join(proc, "fd", fd.Name()))
		switch path {
		case "/dev/tty0":
			tty0 = true
		case "/dev/" + active:
			tty = true
		case "/dev/fb0":
			fb = true
		}
		if err != nil && !os.IsNotExist(err) {
			complete = false
		}
	}
	if !fb {
		// Framebuffer mappings survive close(fd).
		maps, err := os.ReadFile(filepath.Join(proc, "maps"))
		complete = complete && err == nil
		for _, l := range strings.Split(string(maps), "\n") {
			if p := strings.IndexByte(l, '/'); p >= 0 && l[p:] == "/dev/fb0" {
				fb = true
				break
			}
		}
	}
	var found []string
	if tty0 {
		found = append(found, "tty0")
	}
	if tty {
		found = append(found, active)
	}
	if fb {
		found = append(found, "fb0")
	}
	return found, complete
}
