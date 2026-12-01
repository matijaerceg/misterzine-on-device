//go:build linux

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/matijaerceg/misterzine-on-device/internal/platform/mister"
)

// Keep the owned block in sync with deploy/maintenance.py. The stanza in
// the default INI is the opt-in, including after an app update.
const quickStartBlock = "; MisterZine fast menu start\n[MZQuickStart]\nmain=misterzine/menu-start.sh\n; End MisterZine fast menu start\n"

func quickStartConfig(iniPath string) (bool, error) {
	st, err := os.Lstat(iniPath)
	if err != nil || !st.Mode().IsRegular() {
		return false, errors.New("fast start needs a regular MiSTer.ini on the card")
	}
	data, err := os.ReadFile(iniPath)
	if err != nil {
		return false, err
	}
	return inspectQuickStartConfig(data)
}

func inspectQuickStartConfig(data []byte) (bool, error) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if strings.ContainsAny(text, "\r\x00") {
		return false, errors.New("unrecognized MiSTer.ini format")
	}
	// Only our exact block grants permission to use the early entry.
	block := "\n" + quickStartBlock
	before, after, enabled := strings.Cut(text, block)
	// A later main= can override the dispatcher even if it assigns stock Main.
	hasSection := false
	for part, segment := range []string{before, after} {
		if strings.Contains(segment, "; MisterZine fast menu start") || strings.Contains(segment, "; End MisterZine fast menu start") {
			return false, errors.New("the fast-start section has been edited")
		}
		applies := part == 1 // The text after our block starts in its section.
		for _, raw := range strings.Split(segment, "\n") {
			line, _, _ := strings.Cut(raw, ";")
			line = strings.ToLower(strings.TrimSpace(line))
			if strings.HasPrefix(line, "[") || strings.HasPrefix(line, "+") {
				section, _, _ := strings.Cut(line[1:], "]")
				section = strings.TrimSpace(section)
				hasSection = hasSection || line[0] == '[' && section != ""
				if section == "mzquickstart" {
					return false, errors.New("MiSTer.ini already has its own MZQuickStart section")
				}
				matches := section == "mister" || section == "menu" || section == "misterzine" || strings.HasPrefix(section, "video=")
				if prefix, _, wildcard := strings.Cut(section, "*"); wildcard {
					matches = strings.HasPrefix("menu", prefix) || strings.HasPrefix("misterzine", prefix) || strings.HasPrefix("mzquickstart", prefix)
				}
				if line[0] == '[' {
					applies = matches
				} else {
					applies = applies || matches
				}
				continue
			}
			if end := strings.IndexAny(line, "= \t"); applies && end > 0 && line[:end] == "main" && (part == 1 || strings.Trim(line[end:], "= \t") != "mister") {
				return false, errors.New("this menu uses a custom Main")
			}
		}
	}
	if !hasSection {
		return false, errors.New("MiSTer.ini has no recognized sections")
	}
	return enabled, nil
}

func quickStartConfigured(iniPath string) bool {
	enabled, _ := quickStartConfig(iniPath)
	return enabled
}

// Setup uses this before committing the INI edit. All launch files must be
// usable before any selection can resolve to the shortcut program.
func prepareQuickStart(prepare bool) error {
	ini, alt := mister.ActiveIni("/media/fat")
	if alt != 0 {
		return errors.New("fast start is available with the default MiSTer.ini")
	}
	_, err := quickStartConfig(ini)
	if err != nil || !prepare {
		return err
	}
	return ensureQuickStartFiles(filepath.Dir(pidFile))
}

func removeQuickStart() error {
	ini := "/media/fat/MiSTer.ini"
	st, err := os.Lstat(ini)
	if os.IsNotExist(err) || err == nil && !st.Mode().IsRegular() {
		return nil
	}
	if err != nil {
		return err
	}
	data, err := os.ReadFile(ini)
	if os.IsNotExist(err) || err == nil && !bytes.Contains(data, []byte("; MisterZine fast menu start")) {
		return nil
	}
	if err != nil {
		return err
	}
	output, err := exec.Command("python3", filepath.Join(filepath.Dir(pidFile), "maintenance.py"), "remove-quick-start").CombinedOutput()
	if err != nil {
		return fmt.Errorf("removing fast menu start: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}
