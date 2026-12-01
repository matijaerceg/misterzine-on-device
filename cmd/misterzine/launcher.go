//go:build linux

package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/matijaerceg/misterzine-on-device/internal/beta"
	"github.com/matijaerceg/misterzine-on-device/internal/platform/mister"
	"github.com/matijaerceg/misterzine-on-device/internal/store"
	"github.com/matijaerceg/misterzine-on-device/internal/updater"
)

// Main lists cores and MGL files. The resident launcher watches for our MGL's
// setname, opens the script console, and restores Menu when the app exits.
// The entry is "MisterZine Arcade.mgl" in Stable and "MisterZine Arcade
// BETA.mgl" in the members' Beta, the names the menu shows. Wherever a build
// writes its entry it removes the other build's, and MisterZine.mgl, which
// releases before the rename wrote, so a card that moves between the two
// shows one entry. The running app always uses the misterzine setname and
// [MisterZine] INI section, including after the optional quick-start entry.

const (
	startupScript = "/media/fat/linux/user-startup.sh"
	startupMark   = "# misterzine"
	startupLine   = "[[ -e /media/fat/misterzine/misterzine ]] && /media/fat/misterzine/misterzine launcher start"
	stableMGL     = "/media/fat/MisterZine Arcade.mgl"
	betaMGL       = "/media/fat/MisterZine Arcade BETA.mgl"
	legacyMGL     = "/media/fat/MisterZine.mgl" // the entry's old name
	mglBody       = "<mistergamedescription>\n\t<rbf>menu</rbf>\n\t<setname>misterzine</setname>\n</mistergamedescription>\n"
	pidFile       = "/media/fat/misterzine/watch.pid"
	watcherLock   = "/tmp/misterzine-launcher.lock"
	watchLog      = "/media/fat/misterzine/watch.log"
	corenameFile  = "/tmp/CORENAME"
	launchedFile  = "/media/fat/misterzine/launched" // written by the app right before it loads a core
	scriptEntry   = "/media/fat/misterzine/launch.sh"
	bootMark      = "/tmp/misterzine-boot" // /tmp empties at boot: the first watcher of a boot creates it
	menuCore      = "MENU"                 // what Main writes to CORENAME for its own menu
)

// menuMGL is this build's main-menu entry: MisterZine Arcade BETA in the
// beta, MisterZine Arcade in Stable.
func menuMGL() string {
	if beta.On() {
		return betaMGL
	}
	return stableMGL
}

// otherMGLs are the entries this build removes where it writes its own: the
// other build's, and the old name.
func otherMGLs() []string {
	if beta.On() {
		return []string{stableMGL, legacyMGL}
	}
	return []string{betaMGL, legacyMGL}
}

// watchSettings reads the Options the watcher carries out (Open at boot,
// Return after game); the app saves settings.json on every change.
func watchSettings() store.Settings {
	s, _ := store.LoadSettings(filepath.Join(filepath.Dir(pidFile), "settings.json"))
	return s
}

func coreName() string {
	b, _ := os.ReadFile(corenameFile)
	return strings.TrimSpace(string(b))
}

// mainCmdFIFO is Main's command FIFO (a test points it elsewhere).
var mainCmdFIFO = "/dev/MiSTer_cmd"

// sendMainCmd writes one line to Main's command FIFO. Main recreates the
// FIFO each time it restarts (every core load) and opens it a moment after
// it has written CORENAME, so right after a core change the write can find
// no FIFO yet (ENOENT) or no reader (ENXIO); those are retried for 10 s.
func sendMainCmd(line string) error { return sendMainCmdWhile(line, nil) }

// A request tied to a selection must be checked again after waiting for Main
// to recreate its FIFO. Other launches can change CORENAME during the wait.
func sendMainCmdWhile(line string, current func() bool) error {
	var err error
	for i := 0; i < 40; i++ {
		var f *os.File
		if current != nil && !current() {
			return errHandoffCanceled
		}
		if f, err = os.OpenFile(mainCmdFIFO, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			if current != nil && !current() {
				f.Close()
				return errHandoffCanceled
			}
			_, err = f.WriteString(line + "\n")
			f.Close()
			return err
		}
		if !errors.Is(err, syscall.ENXIO) && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		time.Sleep(250 * time.Millisecond)
	}
	return err
}

// openMenuEntry asks Main to load the main-menu entry, as choosing it in the
// menu does (Open at boot, Return after game). The path goes out whole and
// unquoted although it has a space: Main takes the rest of the line after
// load_core as the path, the way the app's own launches pass MRA names.
func openMenuEntry(send func(string) error) error { return send("load_core " + menuMGL()) }

// firstWatcherSinceBoot is true once per boot: the mark lives in /tmp, which
// is empty after power-on, and the watcher a Downloader update restarts or a
// Setup run hours later finds it (or fails the uptime bound).
func firstWatcherSinceBoot() bool {
	if fileExists(bootMark) {
		return false
	}
	os.WriteFile(bootMark, nil, 0644)
	b, _ := os.ReadFile("/proc/uptime")
	if f := strings.Fields(string(b)); len(f) > 0 {
		if up, err := strconv.ParseFloat(f[0], 64); err == nil {
			return up < 300
		}
	}
	return false
}

// awaitMenuAtBoot polls until Main has written a core name after boot and
// reports whether it is the menu: a bootcore from the INI comes up instead
// and is left alone, as is a Main that never appears before the deadline.
func awaitMenuAtBoot(probe func() string, pause func(time.Duration), deadline time.Duration) bool {
	for waited := time.Duration(0); waited < deadline; waited += 250 * time.Millisecond {
		switch probe() {
		case menuCore:
			return true
		case "":
			pause(250 * time.Millisecond)
		default:
			return false
		}
	}
	return false
}

// awaitGameExit follows the core the app just launched: true once the game
// has come up and later given way to Main's menu (the user left it through
// the OSD). False when the game never appeared before loadDeadline, or when
// another core replaced it without passing through the menu (something else
// took over). An empty name is Main between two writes; it is waited out.
func awaitGameExit(probe func() string, pause func(time.Duration), loadDeadline time.Duration) bool {
	game := ""
	for waited := time.Duration(0); game == ""; waited += 250 * time.Millisecond {
		if waited >= loadDeadline {
			return false
		}
		pause(250 * time.Millisecond)
		if core := probe(); core != "" && core != menuCore && !isMisterZineEntry(core) {
			game = core
		}
	}
	for {
		pause(250 * time.Millisecond)
		switch probe() {
		case game, "":
		case menuCore:
			return true
		default:
			return false
		}
	}
}

// followGame waits for the launched game to give way to the menu (see
// awaitGameExit) while the exit chord, when set, is watched on the pads:
// held inside the game, it asks Main for its menu, which ends the wait the
// same way the OSD does. The chord is armed only while the running core is
// a game, never while Main is between cores or on its menu.
func followGame(lg *log.Logger, chord string) bool {
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		mister.WatchExitChord(stop, chord, func() bool {
			core := coreName()
			return core != "" && core != menuCore && !isMisterZineEntry(core)
		}, func() {
			if err := sendMainCmd(restoreMenuCmd()); err != nil {
				lg.Printf("watch: exit chord: %v", err)
			}
		}, lg)
	}()
	exited := awaitGameExit(coreName, time.Sleep, 20*time.Second)
	close(stop)
	<-done
	return exited
}

// followLaunch carries out Return after game and the exit chord for a game
// the app has just launched, and reports whether it asked Main to reopen
// MisterZine (the selection then arrives as a fresh CORENAME write).
func followLaunch(lg *log.Logger, enabled bool) bool {
	ws := watchSettings()
	if !enabled || (!ws.ReturnAfterGame && ws.ExitChord == mister.ExitChordOff) {
		return false
	}
	lg.Printf("watch: following the game (return after game %v, exit chord %s)", ws.ReturnAfterGame, mister.ExitChordName(ws.ExitChord))
	if !followGame(lg, ws.ExitChord) {
		lg.Printf("watch: the game did not load, or another core took over")
		return false
	}
	if !ws.ReturnAfterGame || launcherUpdateActive() {
		return false
	}
	lg.Printf("watch: game exited; reopening MisterZine")
	if err := openMenuEntry(sendMainCmd); err != nil {
		lg.Printf("watch: return after game: %v", err)
		return false
	}
	return true
}

// scriptLaunch reports a launch marker written since seen and moves seen
// to it. The app writes the marker before every launch, and the watcher's
// own sessions read and remove it once the app exits (see watch), so one
// that turns up while the watcher idles came from a session opened through
// Scripts: MisterZine-Run, the way in from Degauss and Console Mode.
func scriptLaunch(path string, seen *time.Time) (string, bool) {
	st, err := os.Stat(path)
	if err != nil || st.ModTime().Equal(*seen) {
		return "", false
	}
	*seen = st.ModTime()
	b, _ := os.ReadFile(path)
	return strings.TrimSpace(string(b)), true
}

// launcherCmd handles: launcher start | stop | status | enable | disable
func launcherCmd(args []string) int {
	if len(args) == 0 {
		fmt.Println("usage: misterzine launcher start|stop|status|enable|disable")
		return 2
	}
	switch args[0] {
	case "quick-check", "quick-prepare":
		if err := prepareQuickStart(args[0] == "quick-prepare"); err != nil {
			fmt.Println(err)
			return 1
		}
		return 0
	case "start":
		// A menu entry can outlast a settings change or the INI that enabled it.
		// Check the active configuration before handing the display to the app.
		if os.Getenv(quickStartEnv) == "1" {
			ini, alt := mister.ActiveIni("/media/fat")
			if !primaryQuickStart(ini, alt) || !launcherEnabled() || !fileExists(menuMGL()) {
				return 1
			}
		}
		return launcherStart()
	case "stop":
		launcherStop()
		return 0
	case "status":
		fmt.Printf("enabled=%v running=%v mgl=%v\n", launcherEnabled(), watcherPID() > 0, fileExists(menuMGL()))
		return 0
	case "enable":
		if err := launcherEnable(); err != nil {
			fmt.Println("enable:", err)
			return 1
		}
		return launcherStart()
	case "disable":
		if err := launcherDisable(); err != nil {
			fmt.Println("disable:", err)
			return 1
		}
		launcherStop()
		return 0
	case "watch":
		return watch()
	}
	fmt.Println("unknown launcher command", args[0])
	return 2
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// warmCache reads the binary and the data cache once so the first start
// after a cold boot is not slower than the ones after it.
func warmCache() {
	exe, _ := os.Executable()
	for _, p := range []string{exe, "/media/fat/misterzine/cache/data.json", "/media/fat/misterzine/cache/meta.json", "/media/fat/misterzine/cache/alts.json"} {
		if p == "" {
			continue
		}
		if f, err := os.Open(p); err == nil {
			io.Copy(io.Discard, f)
			f.Close()
		}
	}
}

// launcherEnabled reports whether the boot script starts the watcher.
func launcherEnabled() bool {
	b, err := os.ReadFile(startupScript)
	return err == nil && hasStartupHook(string(b))
}

func isStartupHook(line string) bool {
	code, _, _ := strings.Cut(strings.TrimSpace(line), "#")
	return strings.TrimSpace(code) == startupLine
}

func hasStartupHook(script string) bool {
	for _, line := range strings.Split(script, "\n") {
		if isStartupHook(line) {
			return true
		}
	}
	return false
}

// ensureMGL makes sure the MGL exists under its proper name. The card is
// case-insensitive, so an older lowercase file answers to the new name too
// and would keep the menu entry lowercase; it is renamed. Downloader may
// also have removed the old path after installing the new one (same file on
// this filesystem), in which case the MGL is written back. The entries under
// the old name and the other build's name go first, so an updated card, or
// one that moved between Stable and Beta, shows one entry; failing that, this
// build's is still written.
func ensureMGL() error {
	ini, alt := mister.ActiveIni("/media/fat")
	body := installedMenuEntry(ini, alt, filepath.Dir(pidFile))
	return ensureMGLBodyAt(menuMGL(), body, otherMGLs()...)
}

func ensureMGLAt(mglPath string, others ...string) error {
	return ensureMGLBodyAt(mglPath, mglBody, others...)
}

func ensureMGLBodyAt(mglPath, body string, others ...string) error {
	for _, other := range others {
		removeMGL(other)
	}
	dir, base := filepath.Split(mglPath)
	if ents, err := os.ReadDir(dir); err == nil {
		exact := false
		for _, e := range ents {
			if e.Name() == base {
				exact = true
			}
		}
		if !exact {
			for _, e := range ents {
				if !e.IsDir() && strings.EqualFold(e.Name(), base) {
					// a case-only rename is a no-op on exFAT: go through a temp name
					tmp := mglPath + ".tmp"
					if err := os.Rename(filepath.Join(dir, e.Name()), tmp); err == nil {
						if err := os.Rename(tmp, mglPath); err == nil {
							return writeMGLBody(mglPath, body)
						}
					}
				}
			}
		}
		if exact {
			return writeMGLBody(mglPath, body)
		}
	}
	return writeMGLBody(mglPath, body)
}

func writeMGLBody(path, body string) error {
	return writeMenuFile(path, body, 0644)
}

func writeMenuFile(path, body string, mode os.FileMode) error {
	if b, err := os.ReadFile(path); err == nil && string(b) == body {
		if mode&0111 == 0 {
			return nil
		}
		if st, err := os.Stat(path); err == nil && st.Mode()&0111 != 0 {
			return nil
		}
	}
	// Replace atomically: Main must never parse a half-written shortcut.
	f, err := os.CreateTemp(filepath.Dir(path), ".misterzine-entry-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.WriteString(body); err != nil {
		f.Close()
		return err
	}
	if err = f.Chmod(mode); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// launcherEnable adds the boot block and makes sure the MGL exists.
func launcherEnable() error {
	if err := ensureMGL(); err != nil {
		return err
	}
	if launcherEnabled() {
		return nil
	}
	b, err := os.ReadFile(startupScript)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	s := string(b)
	if s == "" {
		s = "#!/bin/sh\n"
	}
	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	s += "\n" + startupMark + "\n" + startupLine + "\n"
	return writeStartup(startupScript, []byte(s))
}

// writeStartup preserves the existing script and permissions until the
// replacement is written and synced. Other apps share this boot script.
func writeStartup(path string, b []byte) error {
	mode := os.FileMode(0755)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	} else if !os.IsNotExist(err) {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".misterzine-startup-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err := f.Chmod(mode); err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// removeMGL deletes a main-menu entry under any case of its name.
func removeMGL(path string) error {
	dir, base := filepath.Split(path)
	ents, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, e := range ents {
		if !e.IsDir() && strings.EqualFold(e.Name(), base) {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}

// launcherDisable removes the boot block and the main-menu entry, under
// either build's name and the old one.
func launcherDisable() error {
	if err := removeQuickStart(); err != nil {
		return err
	}
	return disableLauncherFiles(startupScript, stableMGL, betaMGL, legacyMGL)
}

func disableLauncherFiles(startup string, mgls ...string) error {
	b, err := os.ReadFile(startup)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var out []string
	for _, ln := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(ln) == startupMark || isStartupHook(ln) {
			continue
		}
		out = append(out, ln)
	}
	if next := []byte(strings.Join(out, "\n")); !bytes.Equal(next, b) {
		if err := writeStartup(startup, next); err != nil {
			return err
		}
	}
	for _, mgl := range mgls {
		if err := os.Remove(mgl); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func watcherPID() int { return watcherPIDFrom(pidFile) }

func watcherPIDFrom(path string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	if pid <= 0 {
		return 0
	}
	args := processArgs(pid)
	if len(args) != 3 || args[1] != "launcher" || args[2] != "watch" {
		return 0
	}
	// A watcher keeps its original argv[0] when Downloader replaces its
	// executable. Accept the installed program and a separate development
	// build started by this executable.
	self, _ := os.Executable()
	installed := filepath.Join(filepath.Dir(path), "misterzine")
	if args[0] == self || args[0] == installed {
		return pid
	}
	exe, _ := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
	exe = strings.TrimSuffix(exe, " (deleted)")
	if exe == self || exe == installed {
		return pid
	}
	return 0
}

func processArgs(pid int) []string {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil || len(b) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")
}

func appRunning(pids []int) bool {
	for _, pid := range pids {
		args := processArgs(pid)
		if len(args) == 0 {
			continue
		}
		if len(args) > 1 {
			switch args[1] {
			case "launcher", "console-restore", "update-worker", "pilot-watch", "-version", "--version", "-h", "--help":
				continue
			}
		}
		return true
	}
	return false
}

// launcherStart spawns the watcher detached, once.
func launcherStart() int {
	if !fileExists(menuMGL()) && launcherEnabled() {
		ensureMGL()
	}
	if err := startWatcher(watcherLock, pidFile, watchLog); err != nil {
		fmt.Println("start:", err)
		return 1
	}
	return 0
}

func lockWatcher(path string) (*os.File, error) {
	// Never unlink an active lock file: a concurrent opener must share its
	// inode. /tmp clears it on boot, and closing the descriptor unlocks it.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func startWatcher(lockPath, pidPath, logPath string) error {
	lock, err := lockWatcher(lockPath)
	if err != nil {
		return err
	}
	defer lock.Close()
	if watcherPIDFrom(pidPath) != 0 {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	rotateLog(logPath)
	lg, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer lg.Close()
	cmd := exec.Command(exe, "launcher", "watch")
	cmd.Stdout, cmd.Stderr = lg, lg
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(cmd.Process.Pid)), 0644); err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return err
	}
	return cmd.Process.Release()
}

// A direct invocation and an exec after an update must use the same
// registration as launcher start. Never truncate the PID during another start.
func registerWatcher(lockPath, pidPath string) (bool, error) {
	lock, err := lockWatcher(lockPath)
	if err != nil {
		return false, err
	}
	defer lock.Close()
	if pid := watcherPIDFrom(pidPath); pid != 0 {
		return pid == os.Getpid(), nil
	}
	return true, os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0644)
}

// processAncestor follows the actual parent chain, including the login shell
// and Scripts wrapper between the watcher and the on-screen app.
func processAncestor(ancestor, pid int) bool {
	for depth := 0; pid > 1 && depth < 64; depth++ {
		if pid == ancestor {
			return true
		}
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
		if err != nil {
			return false
		}
		parent := 0
		for _, line := range strings.Split(string(b), "\n") {
			if fields := strings.Fields(line); len(fields) == 2 && fields[0] == "PPid:" {
				parent, _ = strconv.Atoi(fields[1])
				break
			}
		}
		if parent == pid {
			return false
		}
		pid = parent
	}
	return false
}

func launcherStop() { stopWatcher(pidFile) }

func stopWatcher(path string) {
	if pid := watcherPIDFrom(path); pid > 0 {
		if processAncestor(pid, os.Getpid()) {
			// This watcher owns our console session. Leave it alive to restore
			// Menu when we exit; watch then stops if the setting is still off.
			return
		}
		syscall.Kill(pid, syscall.SIGTERM)
	}
	os.Remove(path)
}

func removeWatcherPID(path string, pid int) {
	if b, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(b)) == strconv.Itoa(pid) {
		os.Remove(path)
	}
}

// watch is the resident loop.
func watch() int {
	lg := log.New(os.Stdout, "", log.Ltime)
	if active, err := registerWatcher(watcherLock, pidFile); err != nil {
		lg.Printf("watch: register: %v", err)
		return 1
	} else if !active {
		return 0
	}
	defer removeWatcherPID(pidFile, os.Getpid())
	lg.Printf("watch: started, pid %d", os.Getpid())
	logLaunchStage(lg, "watcher started", time.Time{})
	fromEntry := os.Getenv(quickStartEnv) == "1"
	// This flag describes this start only. A later binary update can exec
	// the watcher again in this process.
	os.Unsetenv(quickStartEnv)
	// The menu entry is Setup's to create, not the database's, so a card
	// that has not run Setup shows no entry rather than one that loads the
	// menu core over nothing. An update run removes the copy the database
	// used to track, and the watcher that follows it puts the entry back.
	if !fromEntry && launcherEnabled() {
		ensureMGL()
	}
	exe, _ := os.Executable()
	runningBinary, _ := os.Stat("/proc/self/exe")
	nextBinaryCheck := time.Now()
	if fromEntry || isMisterZineEntry(coreName()) {
		lg.Print("watch: MisterZine already selected at launcher startup; skipping cache warmup")
	} else {
		warmCache()
	}
	if first := firstWatcherSinceBoot(); first && !fromEntry && launcherEnabled() && watchSettings().OpenAtBoot {
		lg.Printf("watch: open at boot: waiting for the menu")
		if awaitMenuAtBoot(coreName, time.Sleep, 2*time.Minute) {
			ensureMGL()
			if err := openMenuEntry(sendMainCmd); err != nil {
				lg.Printf("watch: open at boot: %v", err)
			}
		} else {
			lg.Printf("watch: open at boot: the menu did not come up (bootcore?); leaving it")
		}
	}
	resume := false // the next app run was a return after a game
	// A marker left from before this watcher started is not a launch to
	// follow: the game it names is long gone.
	var launchSeen time.Time
	if st, err := os.Stat(launchedFile); err == nil {
		launchSeen = st.ModTime()
	}
	var kbd *mister.VKeyboard
	defer func() {
		if kbd != nil {
			kbd.Close()
		}
	}()
	// Main rewrites /tmp/CORENAME on every core load, so a fresh write
	// saying "misterzine" is a selection: act on each one once, keyed by
	// the file's mtime. A selection made before the watcher was up (a quick
	// press after a cold boot) counts too: /tmp is empty at boot, so the
	// file cannot be stale.
	var handled time.Time
	var recent observedCores
	for {
		time.Sleep(100 * time.Millisecond)
		if target, ok := scriptLaunch(launchedFile, &launchSeen); ok {
			// Without this a game started from a Scripts session ran
			// unfollowed: no exit chord, no Return after game.
			os.Remove(launchedFile)
			lg.Printf("watch: the app launched %s from a Scripts session", target)
			resume = followLaunch(lg, launcherEnabled())
			continue
		}
		st, err := os.Stat(corenameFile)
		if err != nil || st.ModTime().Equal(handled) {
			continue
		}
		b, err := os.ReadFile(corenameFile)
		if err != nil {
			continue
		}
		core := strings.TrimSpace(string(b))
		recent.observe(core)
		if core == quickStartName {
			handled = st.ModTime()
			// Seeing the outer name means Main initialized the core itself.
			// A dispatched helper execs Main with the inner setname instead.
			if err := reopenQuickSelection(handled); err != nil {
				lg.Printf("watch: reopening quick-start entry: %v", err)
				resume = false
			}
			continue
		}
		if core != "misterzine" {
			if time.Now().After(nextBinaryCheck) {
				nextBinaryCheck = time.Now().Add(2 * time.Second)
				if binaryReplaced(exe, runningBinary) && !launcherUpdateActive() {
					lg.Printf("watch: binary replaced; restarting launcher")
					if kbd != nil {
						kbd.Close()
						kbd = nil
					}
					if err := syscall.Exec(exe, []string{exe, "launcher", "watch"}, os.Environ()); err != nil {
						lg.Printf("watch: replacement could not start: %v; keeping current launcher", err)
						nextBinaryCheck = time.Now().Add(30 * time.Second)
					}
				}
			}
			continue
		}
		handled = st.ModTime()
		if appRunning(pidsOf("misterzine")) {
			lg.Printf("watch: CORENAME says misterzine and the app is already running; leaving it")
			continue
		}
		lg.Printf("watch: misterzine selected in the menu; observed cores %q", recent)
		logLaunchStage(lg, "menu selection observed", handled)
		if externalUpdaterRunning() {
			lg.Printf("watch: another updater is running; finish it before opening MisterZine")
			continue // leave its script console and /tmp/script untouched
		}
		if kbd == nil {
			current := func() bool { return menuSelectionCurrent(handled) && !externalUpdaterRunning() }
			if kbd, err = waitForMenuKeyboard(mister.NewVKeyboard, current, time.Sleep); err != nil {
				lg.Printf("watch: %v", err)
				continue
			}
			time.Sleep(500 * time.Millisecond) // let Main open the new device
			if !current() {
				continue
			}
		}
		os.Remove(launchedFile)
		if err := runFromMenu(lg, kbd, resume, handled); err != nil {
			lg.Printf("watch: %v", err)
			if errors.Is(err, errZaparooConsole) || errors.Is(err, errHandoffCanceled) {
				resume = false
				continue // the current selection or another client owns the screen
			}
		}
		resume = false
		enabled := launcherEnabled()
		if enabled {
			ensureMGL()
		}
		if b, err := os.ReadFile(launchedFile); err == nil {
			// the app itself loaded a core: leave it alone
			os.Remove(launchedFile)
			lg.Printf("watch: the app launched %s; not touching the menu", strings.TrimSpace(string(b)))
			if resume = followLaunch(lg, enabled); resume {
				continue // the selection arrives as a fresh CORENAME write
			}
		} else if waitForMenuRestore(lg, func() (string, bool) {
			b, _ := os.ReadFile(corenameFile)
			return strings.TrimSpace(string(b)), launcherUpdateActive()
		}, time.Sleep) {
			// back to a plain menu, or Console Mode's: resets CORENAME so
			// this does not retrigger
			sendMainCmd(restoreMenuCmd())
		}
		// wait for CORENAME to change before watching again
		for i := 0; i < 40; i++ {
			time.Sleep(250 * time.Millisecond)
			b, _ := os.ReadFile(corenameFile)
			if strings.TrimSpace(string(b)) != "misterzine" {
				break
			}
		}
		if !enabled {
			lg.Printf("watch: launcher disabled; finished the app session and stopping")
			return 0
		}
	}
}

// Degauss (MiSTer.ini main=degauss/MiSTer_Degauss, a fork of Main) runs
// Scripts/degauss.sh on tty2 whenever the menu core comes up, and our MGL
// loads the menu core, so it takes a MisterZine selection too; the
// graphics mode it puts the console in then makes the kernel drop every
// console switch. Choosing MisterZine is a request to open MisterZine, so
// the frontend is closed the way its own Exit closes it (SIGTERM: it puts
// the console and terminal back and exits, and Main returns to its menu)
// before the console is opened. The menu restore after the app brings the
// frontend back.
const (
	frontendName   = "Degauss"
	frontendScript = "degauss.sh" // what Main's /tmp/script runs for it
	frontendProc   = "degauss"    // its process name
)

// frontendScriptRuns reports whether a /tmp/script body runs the frontend:
// a command line whose program is its script.
func frontendScriptRuns(script string) bool {
	for _, line := range strings.Split(script, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && filepath.Base(fields[0]) == frontendScript {
			return true
		}
	}
	return false
}

func pidsOf(name string) []int {
	out, _ := exec.Command("pidof", name).Output()
	var pids []int
	for _, f := range strings.Fields(string(out)) {
		if p, err := strconv.Atoi(f); err == nil && p > 0 {
			pids = append(pids, p)
		}
	}
	return pids
}

// frontendTakingMenu gives the frontend Main starts for this menu load a
// moment to appear: /tmp/script written since the selection and naming its
// script means it is on its way. Without that, or once it is running, the
// answer is immediate.
func frontendTakingMenu(selected time.Time, pause func(time.Duration)) []int {
	for waited := time.Duration(0); waited < 3*time.Second; waited += 250 * time.Millisecond {
		if pids := pidsOf(frontendProc); len(pids) > 0 {
			return pids
		}
		st, err := os.Stat("/tmp/script")
		if err != nil || st.ModTime().Before(selected) {
			return nil
		}
		if b, _ := os.ReadFile("/tmp/script"); !frontendScriptRuns(string(b)) {
			return nil
		}
		pause(250 * time.Millisecond)
	}
	return nil
}

// closeFrontend ends the frontend and waits for the console it drew on to
// be back in text mode, so the console switch that follows is not dropped.
func closeFrontend(lg *log.Logger, selected time.Time, pause func(time.Duration)) {
	pids := frontendTakingMenu(selected, pause)
	if len(pids) == 0 {
		return
	}
	lg.Printf("watch: %s has taken this menu load (pid %v); closing it to open MisterZine", frontendName, pids)
	for _, p := range pids {
		syscall.Kill(p, syscall.SIGTERM)
	}
	for waited := time.Duration(0); waited < 5*time.Second; waited += 100 * time.Millisecond {
		if len(pidsOf(frontendProc)) == 0 && !mister.ConsoleGraphics("/dev/tty2") {
			pause(500 * time.Millisecond) // Main notices the script's end and shows its menu
			lg.Printf("watch: %s closed; the console is free", frontendName)
			return
		}
		pause(100 * time.Millisecond)
	}
	lg.Printf("watch: %s did not close; opening the console anyway", frontendName)
}

// Console Mode (MiSTer.ini main=ConsoleMode/MiSTer_ConsoleMode) runs its own
// build of Main, which keeps the framebuffer console on screen and ignores
// F9: the F9 route parked the screen on an empty tty3, a blinking cursor,
// whether the entry was chosen from Main's menu after quitting Console Mode
// or from an item Console Mode lists. Under it tty2 is taken directly, and
// a session ends on its menu core, which brings its frontend back; the stock
// menu core would leave the player at a login prompt.
const (
	consoleModeMain = "MiSTer_ConsoleMode"               // its Main's process name
	consoleModeUI   = "ConsoleMode_arm"                  // its frontend's process name
	consoleModeMenu = "ConsoleMode/menu_ConsoleMode.rbf" // its menu core, relative, as its own returns load it
)

func consoleModeRunning() bool { return len(pidsOf(consoleModeMain)) > 0 }

// closeConsoleModeFrontend ends a Console Mode frontend still on screen as
// the entry loads. Its Main starts the frontend with its menu core and does
// not end it when the entry's load restarts Main, so Open at boot and
// Return after game, which load the entry as the frontend comes up, found
// its console (tty3) held in graphics mode. The frontend exits on SIGTERM;
// a console left in graphics mode with no frontend running goes back to
// text, or the kernel refuses every switch away from it.
func closeConsoleModeFrontend(lg *log.Logger, pause func(time.Duration)) {
	if pids := pidsOf(consoleModeUI); len(pids) > 0 {
		lg.Printf("watch: Console Mode's frontend is on screen (pid %v); closing it to open MisterZine", pids)
		for _, p := range pids {
			syscall.Kill(p, syscall.SIGTERM)
		}
		for waited := time.Duration(0); waited < 5*time.Second && len(pidsOf(consoleModeUI)) > 0; waited += 100 * time.Millisecond {
			pause(100 * time.Millisecond)
		}
	}
	if len(pidsOf(consoleModeUI)) == 0 && mister.ConsoleGraphics("/dev/tty0") {
		lg.Printf("watch: %s was left in graphics mode; putting it back in text mode", mister.ActiveTTY())
		if err := mister.ConsoleText("/dev/tty0"); err != nil {
			lg.Printf("watch: %v", err)
		}
	}
}

// menuCoreCmd is the MiSTer_cmd line that ends a MisterZine session or a
// game on the menu: Console Mode's menu core under its Main, else Menu.
func menuCoreCmd(consoleMode bool) string {
	if consoleMode {
		return "load_core " + consoleModeMenu
	}
	return "load_core /media/fat/menu.rbf"
}

// runFromMenu opens the console and runs the app wrapper on tty2, like
// Main does for its own Scripts menu, and returns when the app exits.
// resume tells the app it is reopening after a game; selected is when the
// menu selection was written.
func runFromMenu(lg *log.Logger, kbd *mister.VKeyboard, resume bool, selected time.Time) error {
	entry := scriptEntry
	if !fileExists(entry) {
		entry = "/media/fat/Scripts/misterzine.sh"
	}
	return runScriptFromMenu(lg, kbd, resume, selected, entry)
}

func runScriptFromMenu(lg *log.Logger, kbd *mister.VKeyboard, resume bool, selected time.Time, entry string) error {
	marker := launchedFile
	if filepath.Dir(entry) == pilotRoot {
		marker = filepath.Join(pilotRoot, "launched")
	}
	time.Sleep(1200 * time.Millisecond) // Main has just re-executed itself
	lg.Printf("watch: console: active %s, fb mode %q before", mister.ActiveTTY(), mister.SysfsMode())
	closeFrontend(lg, selected, time.Sleep)
	lease, err := borrowZaparooConsole(lg)
	if err != nil {
		return err
	}
	if lease != nil {
		defer func() {
			if fileExists(marker) {
				return // the new core owns Main now
			}
			// The UI can leave while its updater still owns the console.
			// Keep the lease until the same point as the normal menu restore.
			if !waitForMenuRestore(lg, func() (string, bool) {
				return coreName(), launcherUpdateActive()
			}, time.Sleep) {
				return
			}
			if err := lease.release(); err != nil {
				lg.Printf("watch: Zaparoo release: %v", err)
			}
		}()
	} else if consoleModeRunning() {
		closeConsoleModeFrontend(lg, time.Sleep)
		if err := mister.UnlockVTSwitch(); err != nil {
			lg.Printf("watch: %v", err)
		}
		if err := mister.Chvt(2); err != nil {
			return err
		}
		lg.Printf("watch: console open under Console Mode's Main, no F9 needed: active %s, fb mode %q", mister.ActiveTTY(), mister.SysfsMode())
	} else {
		current := func() bool {
			if filepath.Dir(entry) == pilotRoot {
				return coreName() == menuCore
			}
			return menuSelectionCurrent(selected)
		}
		console := menuConsole{
			lg:         lg,
			switchTo:   mister.Chvt,
			active:     mister.ActiveTTY,
			pressF9:    func() error { return kbd.Press(mister.KeyF9) },
			pause:      time.Sleep,
			current:    current,
			logTimeout: func(tty string) { logConsoleSnapshot(lg, "/proc", tty) },
		}
		if err := console.open(); err != nil {
			return err
		}
	}
	args := ""
	if resume {
		args = " --resume"
	}
	launcher := "#!/bin/bash\nexport LC_ALL=en_US.UTF-8\nexport HOME=/root\ncd " + filepath.Dir(entry) + "\n\"" + entry + "\"" + args + "\n"
	if lease != nil {
		launcher = strings.Replace(launcher, "export HOME=/root\n", "export HOME=/root\nexport "+menuLeaseEnv+"=1\n", 1)
	}
	if err := os.WriteFile("/tmp/script", []byte(launcher), 0700); err != nil {
		return err
	}
	lg.Printf("watch: running the app on tty2")
	t0 := time.Now()
	cmd := exec.Command("/sbin/agetty", "-a", "root", "-l", "/tmp/script", "--nohostname", "-L", "tty2", "linux")
	err = cmd.Run()
	lg.Printf("watch: app finished after %v (err=%v)", time.Since(t0).Round(time.Second), err)
	unwedgeMain(lg)
	return nil
}

// unwedgeMain makes a console switch Main is still waiting for. Main's F9
// (its terminal) switches to tty1 and waits for it without a bound; pressed
// just after the menu button, while the app is leaving but tty2 is still in
// graphics mode, the kernel drops the switch and Main waits for good, deaf
// to its menu and to MiSTer_cmd. With the app gone tty2 is back in text
// mode, so the same switch now goes through.
func unwedgeMain(lg *log.Logger) {
	for _, name := range []string{"MiSTer", consoleModeMain, "MiSTer_Degauss"} {
		for _, p := range pidsOf(name) {
			b, _ := os.ReadFile(fmt.Sprintf("/proc/%d/syscall", p))
			n, ok := mister.VTWaitTarget(string(b))
			if !ok {
				continue
			}
			lg.Printf("watch: Main (pid %d) is stuck waiting for tty%d with %s active; switching to it", p, n, mister.ActiveTTY())
			if err := mister.Chvt(n); err != nil {
				lg.Printf("watch: %v", err)
			}
		}
	}
}

var errHandoffCanceled = errors.New("console handoff canceled")

// Main handles F9 by selecting tty1 and toggling the framebuffer. Only a
// transition from a confirmed different console can acknowledge that key.
type menuConsole struct {
	logTimeout func(tty string)
	lg         *log.Logger
	switchTo   func(int) error
	active     func() string
	pressF9    func() error
	pause      func(time.Duration)
	current    func() bool
}

func (c menuConsole) checkOwner() error {
	if !c.current() {
		return fmt.Errorf("%w: menu selection changed", errHandoffCanceled)
	}
	if externalUpdaterRunning() {
		return fmt.Errorf("%w: another updater is running", errHandoffCanceled)
	}
	return nil
}

func (c menuConsole) switchWhileSelected(n int) error {
	// A dropped VT_ACTIVATE is not queued. Reissue just this switch so
	// releasing the console can complete the same selection without another F9.
	for attempt := 1; ; attempt++ {
		err := c.switchTo(n)
		// Chvt can take two seconds. A newer selection or updater owns the
		// screen even if our outstanding switch succeeded or finally expired.
		if canceled := c.checkOwner(); canceled != nil {
			return canceled
		}
		if !errors.Is(err, mister.ErrConsoleSwitchTimeout) || attempt == 4 {
			return err
		}
		if attempt == 1 && c.logTimeout != nil {
			c.logTimeout(c.active())
		}
		c.lg.Printf("watch: %v; retrying switch (%d/4)", err, attempt+1)
	}
}

func (c menuConsole) open() error {
	if err := c.checkOwner(); err != nil {
		return err
	}
	if err := c.switchWhileSelected(3); err != nil {
		return err
	}
	for presses := 1; presses <= 20; presses++ {
		if err := c.pressF9(); err != nil {
			return fmt.Errorf("sending F9: %w", err)
		}
		c.pause(60 * time.Millisecond)
		if err := c.checkOwner(); err != nil {
			return err
		}
		if c.active() != "tty1" {
			continue
		}
		if err := c.switchWhileSelected(2); err != nil {
			return err
		}
		c.lg.Printf("watch: console open after %d F9 press(es): active %s, fb mode %q", presses, c.active(), mister.SysfsMode())
		return nil
	}
	return fmt.Errorf("could not open the console (F9 pressed 20 times, active %s)", c.active())
}

// The idle launcher may be an old inode after Downloader replaced the file.
// Missing or non-regular replacements leave the working process alone.
func binaryReplaced(path string, running os.FileInfo) bool {
	if running == nil || path == "" {
		return false
	}
	current, err := os.Stat(path)
	return err == nil && current.Mode().IsRegular() && !os.SameFile(running, current)
}

// The UI may reopen to its own update screen; an external updater owns the console.
func externalUpdaterRunning() bool {
	if !updater.OtherScript() {
		return false
	}
	s, _ := updater.Read(filepath.Dir(pidFile))
	return !s.Active()
}

func launcherUpdateActive() bool {
	s, _ := updater.Read(filepath.Dir(pidFile))
	return s.Active() || updater.OtherScript()
}

// Keep the updater's console/core intact after the UI exits. If another core
// has already been selected, it owns the screen and must not be replaced.
func waitForMenuRestore(lg *log.Logger, probe func() (string, bool), pause func(time.Duration)) bool {
	announced := false
	for {
		core, active := probe()
		if core != "misterzine" {
			return false
		}
		if !active {
			return true
		}
		if !announced {
			lg.Printf("watch: waiting for updater before restoring Menu")
			announced = true
		}
		pause(500 * time.Millisecond)
	}
}
