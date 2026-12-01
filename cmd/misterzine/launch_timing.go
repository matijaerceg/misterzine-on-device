//go:build linux

package main

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Keep diagnostics off the launch path. Both the watcher and app have the
// same boot clock even before wall-clock synchronization. Each observation
// carries its sampling delay; carrier and a route don't prove Internet access.
func logLaunchStage(lg *log.Logger, stage string, marker time.Time) {
	at := time.Now()
	go func() {
		stamp, age := "unknown", ""
		if up := bootUptime("/proc") - time.Since(at); up >= 0 {
			stamp = up.Round(10 * time.Millisecond).String()
			if !marker.IsZero() {
				// CORENAME may be rewritten; an NTP adjustment can also
				// invalidate its wall-clock age.
				age = "; latest entry write age unknown"
				if d := at.Sub(marker); d >= 0 && d <= up+time.Second {
					age = "; latest entry write age " + d.Round(10*time.Millisecond).String() + " (wall clock)"
				}
			}
		}
		link, route := localNetworkState("/proc/net", "/sys/class/net")
		lg.Printf("startup: %s at uptime %s%s; local link=%s IPv4 default route=%s (sample within %v)", stage, stamp, age, link, route, time.Since(at).Round(time.Millisecond))
	}()
}

func bootUptime(proc string) time.Duration {
	b, err := os.ReadFile(filepath.Join(proc, "uptime"))
	if err != nil {
		return -1
	}
	fields := strings.Fields(string(b))
	if len(fields) == 0 {
		return -1
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return -1
	}
	return time.Duration(seconds * float64(time.Second))
}

func localNetworkState(netProc, netClass string) (link, route string) {
	link, route = "unknown", "unknown"
	// /proc/net/dev limits us to interfaces visible in this network namespace.
	// Never log names, addresses, SSIDs or route contents.
	if b, err := os.ReadFile(filepath.Join(netProc, "dev")); err == nil {
		link = "down"
		for _, line := range strings.Split(string(b), "\n") {
			iface, _, ok := strings.Cut(line, ":")
			iface = strings.TrimSpace(iface)
			if !ok || iface == "lo" || iface == "" {
				continue
			}
			state, _ := os.ReadFile(filepath.Join(netClass, iface, "operstate"))
			switch strings.TrimSpace(string(state)) {
			case "up":
				link = "up"
			case "down", "lowerlayerdown", "notpresent":
			default:
				link = "unknown"
			}
			if link == "up" {
				break
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join(netProc, "route")); err == nil {
		route = "no"
		for _, line := range strings.Split(string(b), "\n") {
			f := strings.Fields(line)
			if len(f) < 8 || f[0] == "lo" || f[1] != "00000000" || f[7] != "00000000" {
				continue
			}
			flags, err := strconv.ParseUint(f[3], 16, 32)
			if err == nil && flags&1 != 0 && flags&0x200 == 0 { // RTF_UP, not RTF_REJECT
				route = "yes"
				break
			}
		}
	}
	return link, route
}
