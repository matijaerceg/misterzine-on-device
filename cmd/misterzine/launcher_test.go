//go:build linux

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/matijaerceg/misterzine-on-device/internal/platform/mister"
)

func TestDisableLauncherPreservesOtherBootHooks(t *testing.T) {
	dir := t.TempDir()
	startup, mgl := filepath.Join(dir, "user-startup.sh"), filepath.Join(dir, "MisterZine Arcade.mgl")
	others := "#!/bin/sh\n# fan control\n/usr/bin/fan start\n"
	if err := os.WriteFile(startup, []byte(others+startupMark+"\n"+startupLine+"\n"), 0751); err != nil {
		t.Fatal(err)
	}
	// MiSTer's login shell uses a restrictive umask. Set the fixture's
	// mode explicitly so this checks preservation, not file creation.
	if err := os.Chmod(startup, 0751); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mgl, []byte(mglBody), 0644); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := disableLauncherFiles(startup, mgl); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(startup)
		if err != nil || string(got) != others {
			t.Fatalf("other boot hooks changed: %q, %v", got, err)
		}
		st, err := os.Stat(startup)
		if err != nil || st.Mode().Perm() != 0751 {
			t.Fatalf("boot script permissions changed: %v, %v", st, err)
		}
		if _, err := os.Stat(mgl); !os.IsNotExist(err) {
			t.Fatal("main-menu entry survived disabling")
		}
	}
}

func TestDisableLauncherWithoutBootScript(t *testing.T) {
	dir := t.TempDir()
	mgl := filepath.Join(dir, "MisterZine Arcade.mgl")
	if err := os.WriteFile(mgl, []byte(mglBody), 0644); err != nil {
		t.Fatal(err)
	}
	if err := disableLauncherFiles(filepath.Join(dir, "missing.sh"), mgl); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(mgl); !os.IsNotExist(err) {
		t.Fatal("menu entry was not removed when the boot hook was already absent")
	}
}

func TestDisableLauncherReportsUnreadableBootScript(t *testing.T) {
	dir := t.TempDir()
	mgl := filepath.Join(dir, "MisterZine Arcade.mgl")
	if err := os.WriteFile(mgl, []byte(mglBody), 0644); err != nil {
		t.Fatal(err)
	}
	if err := disableLauncherFiles(dir, mgl); err == nil {
		t.Fatal("unreadable boot script was silently accepted")
	}
	if _, err := os.Stat(mgl); err != nil {
		t.Fatal("menu entry was removed despite the boot-script failure")
	}
}

func TestLauncherStopKeepsOwningWatcherAlive(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := launcherHelper(ctx, "watcher", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("watcher was killed before finishing its app session: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "menu-restored")); err != nil {
		t.Fatal("watcher did not reach menu restoration after the app exited")
	}
	if _, err := os.Stat(filepath.Join(dir, "watch.pid")); !os.IsNotExist(err) {
		t.Fatal("finished watcher left a PID file behind")
	}
}

func TestLauncherStopStillStopsIdleWatcher(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := launcherHelper(ctx, "idle", dir)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	path := filepath.Join(dir, "watch.pid")
	deadline := time.Now().Add(2 * time.Second)
	for watcherPIDFrom(path) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("idle watcher did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	stopWatcher(path)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("idle watcher did not stop")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("stopped watcher left its PID file behind")
	}
}

func TestOldWatcherCannotRemoveNewWatcherPID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "watch.pid")
	if err := os.WriteFile(path, []byte("222"), 0644); err != nil {
		t.Fatal(err)
	}
	removeWatcherPID(path, 111)
	if b, err := os.ReadFile(path); err != nil || string(b) != "222" {
		t.Fatal("old watcher removed the replacement watcher's PID file")
	}
}

// Keep the real watcher's kernel argv while running the helper in a test binary.
func init() {
	if os.Getenv("MZ_WATCH_TEST_ROLE") != "" && len(os.Args) == 3 && os.Args[1] == "launcher" && os.Args[2] == "watch" {
		os.Args = []string{os.Args[0], "-test.run=^TestWatcherStopHelper$"}
	}
}

func launcherHelper(ctx context.Context, role, dir string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, os.Args[0], "launcher", "watch")
	cmd.Env = append(os.Environ(), "MZ_WATCH_TEST_ROLE="+role, "MZ_WATCH_TEST_DIR="+dir)
	return cmd
}

// A real parent/child process pair models the watcher blocked in cmd.Run
// while the app calls stopWatcher. No MiSTer device files are touched.
func TestWatcherStopHelper(t *testing.T) {
	role, dir := os.Getenv("MZ_WATCH_TEST_ROLE"), os.Getenv("MZ_WATCH_TEST_DIR")
	if role == "" {
		return
	}
	path := filepath.Join(dir, "watch.pid")
	if role == "app" {
		stopWatcher(path)
		if watcherPIDFrom(path) == 0 {
			t.Fatal("app lost its owning watcher")
		}
		return
	}
	if role == "started" {
		registered, err := registerWatcher(filepath.Join(dir, "lock"), path)
		if err != nil || !registered {
			t.Fatalf("duplicate or failed registration: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, "started-"+strconv.Itoa(os.Getpid())), nil, 0600); err != nil {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Second)
		return
	}
	if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0644); err != nil {
		t.Fatal(err)
	}
	if role == "idle" {
		time.Sleep(10 * time.Second)
		return
	}
	defer removeWatcherPID(path, os.Getpid())
	cmd := exec.Command(os.Args[0], "-test.run=^TestWatcherStopHelper$")
	for _, env := range os.Environ() {
		if !strings.HasPrefix(env, "MZ_WATCH_TEST_ROLE=") {
			cmd.Env = append(cmd.Env, env)
		}
	}
	cmd.Env = append(cmd.Env, "MZ_WATCH_TEST_ROLE=app")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("app helper: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(dir, "menu-restored"), []byte("ok"), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentLauncherStarts(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MZ_WATCH_TEST_ROLE", "started")
	t.Setenv("MZ_WATCH_TEST_DIR", dir)
	pidPath := filepath.Join(dir, "watch.pid")
	defer stopWatcher(pidPath)
	var group sync.WaitGroup
	start := make(chan struct{})
	for range 12 {
		group.Go(func() {
			<-start
			if err := startWatcher(filepath.Join(dir, "lock"), pidPath, filepath.Join(dir, "watch.log")); err != nil {
				t.Errorf("launcher start: %v", err)
			}
		})
	}
	close(start)
	group.Wait()
	pid := watcherPIDFrom(pidPath)
	if pid == 0 {
		t.Fatal("no watcher registered")
	}
	for deadline := time.Now().Add(3 * time.Second); !fileExists(filepath.Join(dir, "started-"+strconv.Itoa(pid))); {
		if time.Now().After(deadline) {
			t.Fatal("registered watcher did not start")
		}
		time.Sleep(5 * time.Millisecond)
	}
	started, _ := filepath.Glob(filepath.Join(dir, "started-*"))
	if len(started) != 1 || appRunning([]int{pid}) || !appRunning([]int{pid, os.Getpid()}) {
		t.Fatalf("wanted one watcher, separate from the UI; got %v", started)
	}
}

func TestWatcherPIDRejectsOtherProcess(t *testing.T) {
	dir := t.TempDir()
	// An unrelated program can have exactly the same arguments as a watcher.
	if err := os.WriteFile(filepath.Join(dir, "launcher"), []byte("read line\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", "launcher", "watch")
	cmd.Dir = dir
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	path := filepath.Join(dir, "watch.pid")
	if err := os.WriteFile(path, []byte(strconv.Itoa(cmd.Process.Pid)), 0600); err != nil {
		t.Fatal(err)
	}
	if watcherPIDFrom(path) != 0 || appRunning([]int{cmd.Process.Pid}) {
		t.Fatal("unrelated process accepted as a watcher")
	}
}

func TestWatcherDetectsAtomicBinaryReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "binary")
	if err := os.WriteFile(path, []byte("old"), 0700); err != nil {
		t.Fatal(err)
	}
	running, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if binaryReplaced(path, running) {
		t.Fatal("unchanged binary triggered restart")
	}
	if err := os.WriteFile(path+".new", []byte("new"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".new", path); err != nil {
		t.Fatal(err)
	}
	if !binaryReplaced(path, running) {
		t.Fatal("atomic replacement was missed")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if binaryReplaced(path, running) {
		t.Fatal("missing binary triggered restart")
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if binaryReplaced(path, running) {
		t.Fatal("directory triggered restart")
	}
}

// scriptedCores hands out CORENAME readings in order, repeating the last.
func scriptedCores(names ...string) func() string {
	i := 0
	return func() string {
		if i < len(names)-1 {
			i++
			return names[i-1]
		}
		return names[len(names)-1]
	}
}

func TestFrontendScriptRunsRecognisesDegaussOnly(t *testing.T) {
	degauss := "#!/bin/bash\nexport LC_ALL=en_US.UTF-8\nexport HOME=/root\ncd $(dirname /media/fat/Scripts/degauss.sh)\n/media/fat/Scripts/degauss.sh\n"
	ours := "#!/bin/bash\nexport LC_ALL=en_US.UTF-8\nexport HOME=/root\ncd /media/fat/misterzine\n/media/fat/misterzine/launch.sh --resume\n"
	other := "#!/bin/bash\ncd $(dirname /media/fat/Scripts/update_all.sh)\n/media/fat/Scripts/update_all.sh\necho \"Press any key to continue\"\n"
	for _, c := range []struct {
		name   string
		script string
		want   bool
	}{{"degauss", degauss, true}, {"ours", ours, false}, {"update_all", other, false}, {"empty", "", false}} {
		if got := frontendScriptRuns(c.script); got != c.want {
			t.Fatalf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// Under Console Mode's Main a session ends on its menu core, by the
// relative path its own returns use: only that one brings its frontend
// back (an absolute path or the stock menu core leaves it closed).
func TestMenuCoreCmdFollowsConsoleMode(t *testing.T) {
	if got := menuCoreCmd(false); got != "load_core /media/fat/menu.rbf" {
		t.Fatalf("stock Main: %q", got)
	}
	if got := menuCoreCmd(true); got != "load_core ConsoleMode/menu_ConsoleMode.rbf" {
		t.Fatalf("Console Mode: %q", got)
	}
	if consoleModeRunning() {
		t.Fatal("no MiSTer_ConsoleMode runs on the test host")
	}
}

func TestFrontendTakingMenuIgnoresStaleOrForeignScripts(t *testing.T) {
	// No process named degauss runs on the test host, so the answer is
	// driven by /tmp/script alone: a stale one (older than the selection)
	// and one running something else both mean nothing to close, without
	// waiting. Skipped where /tmp/script cannot be written.
	if runtime.GOOS != "linux" {
		t.Skip("uses Main's /tmp/script path")
	}
	if _, err := os.Stat("/tmp/script"); err == nil {
		t.Skip("a real /tmp/script exists on this host")
	}
	pauses := 0
	pause := func(time.Duration) { pauses++ }
	if got := frontendTakingMenu(time.Now(), pause); got != nil || pauses != 0 {
		t.Fatalf("without /tmp/script: pids %v after %d pauses", got, pauses)
	}
	if err := os.WriteFile("/tmp/script", []byte("#!/bin/bash\n/media/fat/Scripts/degauss.sh\n"), 0700); err != nil {
		t.Skip("cannot write /tmp/script:", err)
	}
	defer os.Remove("/tmp/script")
	if got := frontendTakingMenu(time.Now().Add(time.Minute), pause); got != nil || pauses != 0 {
		t.Fatalf("stale script: pids %v after %d pauses", got, pauses)
	}
	if got := frontendTakingMenu(time.Now().Add(-time.Minute), pause); got != nil || pauses != 12 {
		t.Fatalf("fresh script without the process: pids %v after %d pauses, want 12 (3 s of waiting)", got, pauses)
	}
}

func TestAwaitGameExitFollowsOnlyOurGame(t *testing.T) {
	cases := []struct {
		name  string
		cores []string
		want  bool
	}{
		{"game then menu", []string{"misterzine", "misterzine", "Galaga", "Galaga", "", "Galaga", "MENU"}, true},
		{"launch straight from menu", []string{"MENU", "SNES", "MENU"}, true},
		{"game never loads", []string{"misterzine", "misterzine", "MENU", "MENU"}, false},
		{"another core took over", []string{"Galaga", "Galaga", "NES", "MENU"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pauses := 0
			got := awaitGameExit(scriptedCores(c.cores...), func(time.Duration) {
				if pauses++; pauses > 100 {
					t.Fatal("never settled")
				}
			}, 1*time.Second)
			if got != c.want {
				t.Fatalf("returned %v after %d pauses, want %v", got, pauses, c.want)
			}
		})
	}
}

func TestScriptLaunchReportsEachNewMarkerOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "launched")
	write := func(target string, at time.Time) {
		t.Helper()
		if err := os.WriteFile(path, []byte(target+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	var seen time.Time
	if _, ok := scriptLaunch(path, &seen); ok {
		t.Fatal("no marker reported as a launch")
	}

	// a marker from before the watcher started: the watcher takes its time as seen
	stale := time.Date(2026, 9, 30, 21, 0, 0, 0, time.UTC)
	write("/media/fat/_Arcade/1942 (Revision B).mra", stale)
	seen = stale
	if _, ok := scriptLaunch(path, &seen); ok {
		t.Fatal("the stale marker was reported as a launch")
	}

	launch := stale.Add(time.Hour)
	write("/media/fat/_Arcade/4-D Warriors.mra", launch)
	if got, ok := scriptLaunch(path, &seen); !ok || got != "/media/fat/_Arcade/4-D Warriors.mra" {
		t.Fatalf("new marker: %q, %v", got, ok)
	}
	if !seen.Equal(launch) {
		t.Fatalf("seen = %v, want %v", seen, launch)
	}
	if _, ok := scriptLaunch(path, &seen); ok {
		t.Fatal("the same marker was reported twice")
	}

	write("/media/fat/_Arcade/Galaga (Midway).mra", launch.Add(time.Minute))
	if got, ok := scriptLaunch(path, &seen); !ok || got != "/media/fat/_Arcade/Galaga (Midway).mra" {
		t.Fatalf("rewritten marker: %q, %v", got, ok)
	}
}

func TestAwaitMenuAtBootLeavesBootcoreAlone(t *testing.T) {
	for _, c := range []struct {
		cores []string
		want  bool
	}{
		{[]string{"", "", "MENU"}, true},
		{[]string{"", "SNES"}, false},
		{[]string{""}, false}, // Main never wrote a name before the deadline
	} {
		if got := awaitMenuAtBoot(scriptedCores(c.cores...), func(time.Duration) {}, 2*time.Second); got != c.want {
			t.Fatalf("%v: got %v", c.cores, got)
		}
	}
}

func TestMenuRestoreWaitsForUpdateAndRespectsCoreChanges(t *testing.T) {
	for _, nextCore := range []string{"misterzine", "SNES", "MENU", ""} {
		t.Run(nextCore, func(t *testing.T) {
			var logs bytes.Buffer
			polls, waits := 0, 0
			restore := waitForMenuRestore(log.New(&logs, "", 0), func() (string, bool) {
				polls++
				if polls <= 3 {
					return "misterzine", true
				}
				return nextCore, false
			}, func(time.Duration) {
				waits++
				if waits > 3 {
					t.Fatal("never stopped waiting")
				}
			})
			if waits != 3 || restore != (nextCore == "misterzine") {
				t.Fatalf("restore=%v waits=%d", restore, waits)
			}
			if strings.Count(logs.String(), "waiting for updater") != 1 {
				t.Fatal("wait logging missing or repeated")
			}
		})
	}
}

func TestMenuConsoleHandoff(t *testing.T) {
	t.Setenv("MISTERZINE_UPDATER_SCOPE", t.TempDir())
	denied := mister.ErrConsoleSwitchTimeout
	ioErr := errors.New("device unavailable")
	for _, tc := range []struct {
		name            string
		park, take      []error
		cancelAfter     string
		keyErr, wantErr error
		want            []string
	}{
		{name: "ready", want: []string{"tty3", "F9", "tty2"}},
		{name: "cold boot drops both switches once", park: []error{denied, nil}, take: []error{denied, nil}, want: []string{"tty3", "tty3", "F9", "tty2", "tty2"}},
		{name: "stuck on initial tty1 never acknowledges F9", park: []error{denied, denied, denied, denied}, wantErr: denied, want: []string{"tty3", "tty3", "tty3", "tty3"}},
		{name: "tty2 held after F9", take: []error{denied, denied, denied, denied}, wantErr: denied, want: []string{"tty3", "F9", "tty2", "tty2", "tty2", "tty2"}},
		{name: "unavailable device", park: []error{ioErr}, wantErr: ioErr, want: []string{"tty3"}},
		{name: "selection changes while held", park: []error{denied}, cancelAfter: "tty3", wantErr: errHandoffCanceled, want: []string{"tty3"}},
		{name: "selection changes after F9", cancelAfter: "F9", wantErr: errHandoffCanceled, want: []string{"tty3", "F9"}},
		{name: "keyboard disconnected", keyErr: ioErr, wantErr: ioErr, want: []string{"tty3", "F9"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			active := "tty1"
			failures := map[int][]error{2: tc.take, 3: tc.park}
			c := menuConsole{
				lg:      log.New(io.Discard, "", 0),
				current: func() bool { return len(calls) == 0 || calls[len(calls)-1] != tc.cancelAfter },
				pause:   func(time.Duration) {},
				active:  func() string { return active },
				pressF9: func() error {
					calls = append(calls, "F9")
					active = "tty1"
					return tc.keyErr
				},
				switchTo: func(n int) error {
					tty := fmt.Sprintf("tty%d", n)
					calls = append(calls, tty)
					if pending := failures[n]; len(pending) > 0 {
						failures[n] = pending[1:]
						if pending[0] != nil {
							return pending[0]
						}
					}
					active = tty
					return nil
				},
			}
			if err := c.open(); !errors.Is(err, tc.wantErr) || !reflect.DeepEqual(calls, tc.want) {
				t.Fatalf("open: %v, calls %v; want %v, %v", err, calls, tc.wantErr, tc.want)
			}
		})
	}
}

// A selection or updater can take over during a blocking console switch,
// including one which eventually reports success or hits its final timeout.
func TestMenuConsoleOwnerDuringRetry(t *testing.T) {
	for _, tc := range []struct {
		name             string
		tty, attempt     int
		updater, timeout bool
		keys             int
	}{
		{"update starts as parking retry succeeds", 3, 2, true, false, 0},
		{"update starts as final switch succeeds", 2, 2, true, false, 1},
		{"reselection during last timeout", 3, 4, false, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("MISTERZINE_UPDATER_SCOPE", dir)
			selected := true
			tries, keys := 0, 0
			c := menuConsole{
				lg:      log.New(io.Discard, "", 0),
				current: func() bool { return selected },
				pause:   func(time.Duration) {},
				active:  func() string { return "tty1" },
				pressF9: func() error { keys++; return nil },
				switchTo: func(n int) error {
					if n != tc.tty {
						return nil
					}
					tries++
					if tries < tc.attempt {
						return mister.ErrConsoleSwitchTimeout
					}
					if tc.updater {
						// Real process discovery, with a harmless stand-in for Update All.
						cmd := exec.Command("sh", "-c", "read line", filepath.Join(dir, "update_all.sh"))
						in, err := cmd.StdinPipe()
						if err != nil {
							t.Fatal(err)
						}
						if err = cmd.Start(); err != nil {
							t.Fatal(err)
						}
						t.Cleanup(func() { in.Close(); cmd.Wait() })
						if !externalUpdaterRunning() {
							t.Fatal("fixture updater is not visible")
						}
					} else {
						selected = false
					}
					if tc.timeout {
						return mister.ErrConsoleSwitchTimeout
					}
					return nil
				},
			}
			if err := c.open(); !errors.Is(err, errHandoffCanceled) || keys != tc.keys || tries != tc.attempt {
				t.Fatalf("got %v, %d keys and %d attempts; want cancellation, %d keys and %d attempts", err, keys, tries, tc.keys, tc.attempt)
			}
		})
	}
}
