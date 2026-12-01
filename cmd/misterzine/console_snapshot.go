//go:build linux

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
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

var consoleScan sync.Mutex

// The scan is best effort. Neither an unusually busy /proc nor slow log
// output should delay a retry or queue more scans while one is running.
func logConsoleSnapshot(lg *log.Logger, proc, tty string) {
	if !consoleScan.TryLock() {
		return
	}
	go func() {
		defer consoleScan.Unlock()
		lg.Printf("watch: after switch timeout: %s", consoleSnapshot(proc, tty))
	}()
}

// A graphics client can close its VT descriptor while the VT stays in
// graphics mode. An idle getty can also hold an open tty. These observations
// cannot establish screen ownership.
func consoleSnapshot(proc, tty string) string {
	uptime := "unknown"
	if up := bootUptime(proc); up >= 0 {
		uptime = fmt.Sprintf("%.2fs", up.Seconds())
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
	fdDir := filepath.Join(proc, "fd")
	dir, err := os.Open(fdDir)
	complete := err == nil
	if err == nil {
		for {
			fds, readErr := dir.Readdirnames(64)
			for _, fd := range fds {
				path, err := os.Readlink(filepath.Join(fdDir, fd))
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
			if readErr != nil {
				complete = complete && readErr == io.EOF
				break
			}
		}
		dir.Close()
	}
	if !fb {
		// Framebuffer mappings survive close(fd).
		fb, err = hasFramebufferMap(filepath.Join(proc, "maps"))
		complete = complete && err == nil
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

func hasFramebufferMap(path string) (bool, error) {
	maps, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer maps.Close()
	scan := bufio.NewScanner(maps)
	for scan.Scan() {
		line := scan.Bytes()
		if p := bytes.IndexByte(line, '/'); p >= 0 && bytes.Equal(line[p:], []byte("/dev/fb0")) {
			return true, nil
		}
	}
	return false, scan.Err()
}
