//go:build linux

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalNetworkState(t *testing.T) {
	net := t.TempDir()
	class := t.TempDir()
	w := func(path, s string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(link, route string) {
		t.Helper()
		l, r := localNetworkState(net, class)
		if l != link || r != route {
			t.Errorf("local network = (%s, %s), want (%s, %s)", l, r, link, route)
		}
	}
	check("unknown", "unknown")
	w(filepath.Join(net, "dev"), "lo: 100 2\n")
	w(filepath.Join(net, "route"), "Iface Destination Gateway Flags RefCnt Use Metric Mask\n")
	check("down", "no")
	w(filepath.Join(net, "dev"), "lo: 100 2\n wlan0: 10 3\n")
	check("unknown", "no")
	if err := os.Mkdir(filepath.Join(class, "wlan0"), 0755); err != nil {
		t.Fatal(err)
	}
	w(filepath.Join(class, "wlan0", "operstate"), "up\n")
	w(filepath.Join(net, "route"), "wlan0 00000000 ABCDEF01 0201 0 0 0 00000000\nwlan0 00000000 12345678 0003 0 0 0 000000FF\n")
	check("up", "no")
	w(filepath.Join(net, "route"), "wlan0 00000000 ABCDEF01 0003 0 0 0 00000000\n")
	check("up", "yes")
}
