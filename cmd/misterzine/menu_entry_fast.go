//go:build linux

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matijaerceg/misterzine-on-device/internal/platform/mister"
)

const (
	quickStartName   = "MZQuickStart"
	quickStartInner  = "menu-entry.mgl"
	quickStartScript = "menu-start.sh"
	quickStartEnv    = "MISTERZINE_MENU_SELECTED"
)

// MiSTer passes the loaded RBF and outer MGL to the per-core Main override.
// Reusing that MGL would dispatch this script again. The inner entry's
// original setname preserves the user's [MisterZine] settings.
func quickStartShell(entry string) string {
	return `#!/bin/sh
app=/media/fat/misterzine
case "$1" in /*) rbf=$1;; *) rbf=/media/fat/$1;; esac
case "$2" in /*) xml=$2;; *) xml=/media/fat/$2;; esac
if [ "$rbf" -ef /media/fat/menu.rbf ] && [ "$xml" -ef "` + entry + `" ] && [ -r "$app/` + quickStartInner + `" ] && ` + quickStartEnv + `=1 "$app/misterzine" launcher start; then
	exec /media/fat/MiSTer "$1" "$app/` + quickStartInner + `"
fi
exec /media/fat/MiSTer "$1"
`
}

func isMisterZineEntry(core string) bool { return core == "misterzine" || core == quickStartName }

func ensureQuickStartFiles(appDir string) error {
	if err := writeMGLBody(filepath.Join(appDir, quickStartInner), mglBody); err != nil {
		return err
	}
	return writeMenuFile(filepath.Join(appDir, quickStartScript), quickStartShell(menuMGL()), 0755)
}

func primaryQuickStart(ini string, alt int) bool {
	return alt == 0 && quickStartConfigured(ini)
}

func installedMenuEntry(ini string, alt int, appDir string) string {
	if primaryQuickStart(ini, alt) && ensureQuickStartFiles(appDir) == nil {
		return strings.Replace(mglBody, ">misterzine<", ">"+quickStartName+"<", 1)
	}
	return menuEntryBody(frontendMenuCore(mister.ReadIni(ini).Main, fileExists))
}

// The setname alone is not proof of ownership: a different MGL can use it.
// Main retains the selected XML path as its second argument across a reload.
func mainOpenedEntry(cmdline []byte, card, entry string) bool {
	args := bytes.Split(cmdline, []byte{0})
	if len(args) < 3 || len(args[2]) == 0 {
		return false
	}
	xml := string(args[2])
	if !filepath.IsAbs(xml) {
		xml = filepath.Join(card, xml)
	}
	actual, err := os.Stat(xml)
	if err != nil {
		return false
	}
	wanted, err := os.Stat(entry)
	return err == nil && os.SameFile(actual, wanted)
}

func selectedEntryProcess() string {
	ini, _ := mister.ActiveIni("/media/fat")
	main := mister.ReadIni(ini).Main
	if main == "" {
		main = "MiSTer"
	}
	for _, pid := range pidsOf(filepath.Base(main)) {
		path := fmt.Sprintf("/proc/%d/cmdline", pid)
		b, err := os.ReadFile(path)
		if err == nil && mainOpenedEntry(b, "/media/fat", menuMGL()) {
			return path
		}
	}
	return ""
}

// An alternate INI without the dispatch stanza, or a missing script, can
// leave the outer name active. Reload only the inner entry; a failed request
// never reselects the entry that sent it here.
func reopenQuickSelection(selected time.Time) error {
	process := selectedEntryProcess()
	if process == "" {
		return errHandoffCanceled
	}
	current := func() bool {
		b, err := os.ReadFile(process)
		if err != nil || !mainOpenedEntry(b, "/media/fat", menuMGL()) {
			return false
		}
		st, err := os.Stat(corenameFile)
		return err == nil && st.ModTime().Equal(selected) && coreName() == quickStartName && launcherEnabled() && !launcherUpdateActive() && !appRunning(pidsOf("misterzine"))
	}
	// Main can rewrite CORENAME during one load. Let a transient outer name
	// settle before sending a second core load, and honor a new selection.
	time.Sleep(200 * time.Millisecond)
	if !current() {
		return errHandoffCanceled
	}
	inner := filepath.Join(filepath.Dir(pidFile), quickStartInner)
	if err := writeMGLBody(inner, menuEntryBody(configuredMenuCore())); err != nil {
		return err
	}
	return sendMainCmdWhile("load_core "+inner, current)
}
