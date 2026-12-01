//go:build linux

// misterzine is the device binary: it runs the app on the MiSTer's
// framebuffer from the main-menu launcher. See deploy/launch.sh.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"github.com/matijaerceg/misterzine-on-device/internal/access"
	"image"
	"image/png"
	"log"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/matijaerceg/misterzine-on-device/internal/app"
	"github.com/matijaerceg/misterzine-on-device/internal/beta"
	"github.com/matijaerceg/misterzine-on-device/internal/buildinfo"
	"github.com/matijaerceg/misterzine-on-device/internal/data"
	"github.com/matijaerceg/misterzine-on-device/internal/debugsrv"
	"github.com/matijaerceg/misterzine-on-device/internal/fetch"
	"github.com/matijaerceg/misterzine-on-device/internal/images"
	"github.com/matijaerceg/misterzine-on-device/internal/mgl"
	"github.com/matijaerceg/misterzine-on-device/internal/platform"
	"github.com/matijaerceg/misterzine-on-device/internal/platform/mister"
	"github.com/matijaerceg/misterzine-on-device/internal/report"
	"github.com/matijaerceg/misterzine-on-device/internal/scan"
	"github.com/matijaerceg/misterzine-on-device/internal/snapshot"
	"github.com/matijaerceg/misterzine-on-device/internal/store"
	"github.com/matijaerceg/misterzine-on-device/internal/updater"
)

const logMax = 1 << 20

type host struct {
	pageFrames                    []pageFrameTiming
	pageLastAt                    time.Time
	pageLastScreen                string
	scanningNeoGeoFolder          bool // option captured by the running scan
	root, card                    string
	directVideo                   bool // MiSTer.ini direct_video=1: Main scales a low-line framebuffer per axis
	lg                            *log.Logger
	console                       *mister.Console
	cmd                           *mister.Cmd
	fb                            *mister.FB
	input                         *mister.Input
	a                             *app.App
	settings                      store.Settings
	state                         store.State
	favs                          store.Favorites
	events                        chan platform.Event
	uiRun                         chan func()
	quit                          chan struct{}
	launch                        string
	dirty                         bool // state needs saving
	stopRequested                 atomic.Bool
	lostCh                        chan struct{} // the screen-lost probe fired
	debugEnabled                  bool          // input logging and frame performance measurements
	lastEv                        time.Time
	checkFailed                   atomic.Bool
	dataUpdated                   time.Time // the data's build time, for the clock check
	slowLog                       time.Time
	detailFrames                  []pageFrameTiming
	detailLastAt                  time.Time
	layoutFrames                  []layoutFrameTiming
	layoutLastAt                  time.Time
	stats                         frameStats
	saverMisses, saverBlankFrames int // the saver loop's frames and the ones that missed their blank (debug)
	sig                           chan os.Signal
	favDirty                      bool
	favLoadFailed                 bool // preserve a favorites file we could not read
	arcadeBack                    bool // the free build asks whether to go back to MisterZine Arcade (channel_guard.go)
	saveAt                        time.Time
	saveRetry                     bool
	setDirty                      bool
	clock                         platform.Clock
	client                        *fetch.Client
	img                           *images.Service
	roms                          *scan.ROMCheck
	romReportMu                   sync.RWMutex
	romList                       string // where each finished sweep writes its list of problems; "" = nowhere
	index                         *scan.Index
	savedCard                     *cardInventory              // last complete inventory until this run verifies the card
	pendingCatalogue              atomic.Pointer[fetch.Fresh] // also checked by the worker before it saves the new inventory
	cardScanProblem               string                      // last failed scan, for an empty card-filtered list
	status                        []data.Status
	owners                        map[string]string // row key -> the row whose file sits at its MRA path (scan.Statuses)
	alts                          map[string][]string
	altCores                      map[string]string // version path -> its own core, for versions on other cores (scanResult.altCores)
	altSets                       map[string]string // version path -> its setname, for the same versions (scanResult.altSets)
	altGen                        string            // the dataset generation alts belongs to
	localSaved                    bool              // UI-owned: the local rows on show are the last run's (local_cache.go), not yet confirmed by a complete scan
	familyCache                   scan.FamilyCache
	scanCh                        chan scanResult
	timeSample                    atomic.Pointer[serverClockSample]
	checkRunning                  bool // UI-owned; held until the result is installed
	checkPending                  bool
	nextCheck                     time.Time
	nextAppCheck                  time.Time
	appCheckRetry                 time.Duration
	appCheckRunning               bool
	scanRunning                   bool
	scanPending                   bool
	nextScanRetry                 time.Time
	scanRetryDelay                time.Duration
	manualScan                    bool
	prefetchSet                   bool // the picture service has its prefetch list (after the first scan)
	netCh                         chan string
	updates                       chan updateResult
	updatePending                 bool
	updateReadError               string // UI-owned; suppress repeated status-read diagnostics
	updateRunning                 bool
	updateWatch                   atomic.Bool // the status poll runs fast: a run is on or starting
	canvasDue                     time.Time
	sweepDue                      time.Time // when the ROM sweep a scan asked for starts; zero = none due
	appliedCanvas                 string
	restartRequested              bool
	troubleshooting               supportHost
	iniLine                       string    // the INI summary the log opens with, for the card report
	iniMain                       string    // the INI's main=, "" for the stock Main, for the card report
	scanDiag                      *scanDiag // UI-owned: the latest finished card scan, for the card report
	reportSending                 atomic.Bool
}

func main() {
	// fewer collections (the decoder allocates a lot), with a hard cap
	debug.SetGCPercent(400)
	debug.SetMemoryLimit(96 << 20)
	// ahead of Main and the resident services when a frame is due
	syscall.Setpriority(syscall.PRIO_PROCESS, 0, -10)
	if len(os.Args) > 1 && os.Args[1] == "console-restore" {
		mister.RestoreAll()
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "pilot-watch" && neoGeoPilot {
		os.Exit(pilotWatch())
	}
	if len(os.Args) > 1 && os.Args[1] == "launcher" {
		if neoGeoPilot {
			fmt.Fprintln(os.Stderr, "Test build: use Scripts/MisterZine-NeoGeo-TEST.sh")
			os.Exit(2)
		}
		os.Exit(launcherCmd(os.Args[2:]))
	}
	if len(os.Args) == 6 && os.Args[1] == "update-worker" {
		if neoGeoPilot {
			os.Exit(2)
		}
		os.Exit(updater.Worker(os.Args[2], os.Args[3], os.Args[4], os.Args[5]))
	}
	defaultRoot := "/media/fat/misterzine"
	if neoGeoPilot {
		defaultRoot = pilotRoot
	}
	root := flag.String("root", defaultRoot, "config directory")
	card := flag.String("card", "/media/fat", "card root")
	ini := flag.String("ini", "", "MiSTer INI path; empty follows Main's active (alternative) INI on the card")
	debugAddr := flag.String("debug-http", "", "LAN debug server address, e.g. :8195")
	version := flag.Bool("version", false, "print the version and exit")
	resume := flag.Bool("resume", false, "reopened by the launcher after a game: start on that game")
	flag.Parse()
	if *version {
		fmt.Println("misterzine " + buildinfo.String())
		if err := beta.Validate(); err != nil {
			// the release workflow checks a beta build this way
			fmt.Fprintln(os.Stderr, "misterzine:", err)
			os.Exit(2)
		}
		return
	}
	if neoGeoPilot && filepath.Clean(*root) != pilotRoot {
		fmt.Fprintln(os.Stderr, "Test build requires its separate config directory")
		os.Exit(2)
	}
	os.Exit(run(*root, *card, *ini, *debugAddr, *resume))
}

func run(root, card, iniPath, debugAddr string, resume bool) (code int) {
	os.MkdirAll(filepath.Join(root, "cache"), 0755)
	lg := openLog(filepath.Join(root, "log.txt"))
	lg.Printf("==== misterzine %s pid %d args %v", buildinfo.String(), os.Getpid(), os.Args[1:])
	t0 := time.Now()
	h := &host{root: root, card: card, lg: lg, events: make(chan platform.Event, 256), uiRun: make(chan func(), 8), quit: make(chan struct{}), netCh: make(chan string, 4), scanCh: make(chan scanResult, 1)}

	// settings, state, favorites
	var serr error
	if h.settings, serr = store.LoadSettings(filepath.Join(root, "settings.json")); serr != nil && !errors.Is(serr, os.ErrNotExist) {
		lg.Printf("settings: %v", serr)
	}
	hasState := true
	if err := store.Load(filepath.Join(root, "state.json"), &h.state); err != nil {
		hasState = false
		if !errors.Is(err, os.ErrNotExist) {
			lg.Printf("state: %v", err)
		}
	}
	h.loadFavorites()

	iniAlt := 0
	if iniPath == "" {
		iniPath, iniAlt = mister.ActiveIni(card)
	}
	ini := mister.ReadIni(iniPath)
	h.iniLine = fmt.Sprintf("%s alt=%d found=%v osd_rotate=%d direct_video=%d vga_scaler=%d fb_terminal=%d video_mode=%q menu_pal=%d analog-visible=%v",
		filepath.Base(iniPath), iniAlt, ini.Found, ini.OSDRotate, ini.DirectVideo, ini.VGAScaler, ini.FBTerminal, ini.VideoMode, ini.MenuPal, ini.AnalogVisible())
	h.directVideo = ini.DirectVideo == 1
	h.iniMain = ini.Main
	lg.Printf("ini: %s", h.iniLine)
	if ini.Found && !ini.AnalogVisible() {
		if ini.DirectVideoAuto() {
			lg.Printf("WARNING: direct_video=2 only reaches the analog port through an HDMI DAC; on a JAMMA cabinet such as a MiSTercade add vga_scaler=1 and video_mode=320,16,32,16,240,4,3,16,6048 under a [Menu] section (see docs/TROUBLESHOOTING.md, JAMMA cabinets)")
		} else {
			lg.Printf("WARNING: the framebuffer cannot reach the analog port with this MiSTer.ini; on a CRT-only setup add direct_video=1 (or vga_scaler=1 + a 15 kHz video_mode) under a [Menu] section, or under [MisterZine] to affect MisterZine alone; the framebuffer is never Y/C-encoded, so with vga_mode=svideo or cvbs the [MisterZine] direct_video=1 section shows MisterZine in black and white (see docs/TROUBLESHOOTING.md, S-Video and composite)")
		}
	}
	rotation := startupRotation(h.settings, ini)

	// data: cache, else the embedded snapshot; the site's last tables first,
	// so the rows take their source and core names from them
	h.loadTables()
	rows, meta, source := h.loadData()
	ncat := len(rows)
	// and the card's own games as the last scan found them, until this
	// run's scan confirms or replaces them
	rows, nlocal, localNote := h.withSavedLocalRows(rows, meta.Hash)
	h.localSaved = nlocal > 0
	upd, _ := data.ParseMetaTime(meta.Updated)
	now := time.Now()
	trusted := !upd.IsZero() && now.After(upd.Add(-24*time.Hour))
	h.clock = platform.Clock{Now: h.now, Trusted: trusted}
	h.dataUpdated = upd
	ds := data.Ingest(rows, meta.Hash, upd)
	h.restoreCard(ds)
	lg.Printf("data: %d rows from %s%s, hash %.8s, updated %s, clock trusted=%v (%v)", ncat, source, localNote, meta.Hash, meta.Updated, trusted, time.Since(t0).Round(time.Millisecond))

	// platform
	var err error
	if h.console, err = mister.AcquireConsole(lg); err != nil {
		fmt.Fprintln(os.Stderr, "misterzine:", err)
		lg.Printf("console: %v", err)
		return 2
	}
	defer h.cleanup()
	defer func() {
		if r := recover(); r != nil {
			lg.Printf("PANIC: %v\n%s", r, debug.Stack())
			h.cleanup()
			code = 70
		}
	}()
	if h.cmd, err = mister.NewCmd(lg); err != nil {
		lg.Printf("cmd: %v", err)
	}
	// Apply the saved picture area at startup; existing settings keep their size.
	h.appliedCanvas = h.settings.Canvas
	if h.appliedCanvas != "full" && h.appliedCanvas != "320x240" {
		h.appliedCanvas = "fit"
	}
	if h.fb, err = mister.OpenFB(h.cmd, h.canvasChooser(h.appliedCanvas), ini.VideoMode, lg); err != nil {
		lg.Printf("fb: %v", err)
		return 3
	}
	h.input = mister.OpenInput(lg)
	go func() {
		for ev := range h.input.Events() {
			h.events <- ev
		}
	}()
	h.sig = make(chan os.Signal, 2)
	signal.Notify(h.sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	// pictures
	h.client = fetch.NewClient(buildinfo.Version)
	h.img = images.New(filepath.Join(root, "shots"), h.client, lg, 24<<20)
	h.img.SetVideoTiming(debugAddr != "")
	// the prefetch list, and the count of its pictures already on the
	// card, wait for the first card scan (receiveScan): counting stats
	// thousands of files, which the scan is doing too
	h.roms = scan.NewROMCheck(card)
	h.roms.Slow = func(rel string, d time.Duration) {
		lg.Printf("rom sweep: slow check %s (%v)", rel, d.Round(time.Millisecond))
	}
	h.roms.CachePath = filepath.Join(root, "cache", "roms.json")
	h.romList = romListPath(root, access.Load(root), h.settings.ShowBetaFeatures)

	// app
	h.arcadeBack = false
	if h.arcadeBack {
		lg.Printf("arcade back: the card had MisterZine Arcade and follows the free releases; asking once")
	}
	favSet := h.favs.Set()
	cfg := app.Config{
		MeasureVideo: debugAddr != "",
		PhysW:        h.fb.CanvasW, PhysH: h.fb.CanvasH, Rotation: rotation, SafeInsetX: h.settings.InsetX, SafeInsetY: h.settings.InsetY,
		Now: h.now, TimerNow: time.Now, ClockTrusted: trusted, Favorites: favSet, Images: h.img, Scroll: h.settings.Scroll, HoldDelay: h.settings.HoldDelay,
		Screensaver:          h.settings.Screensaver,
		SaverDisabled:        h.settings.SaverDisabled,
		TransitionsDisabled:  h.settings.TransitionsDisabled,
		LaunchTransition:     h.settings.LaunchTransition,
		SmoothScrollDisabled: h.settings.SmoothScrollDisabled,
		SaverStyle:           h.settings.SaverStyle,
		SaverBright:          h.settings.SaverBright,
		SaverDim:             h.settings.SaverDim,
		SaverInfo:            h.settings.SaverInfo,
		SaverCard:            h.settings.SaverCard, SaverRotation: h.settings.SaverRotation, SaverFavorites: h.settings.SaverFavorites, SaverResolution: h.settings.SaverResolution,
		RememberSort:         h.settings.RememberSort,
		FollowRotation:       h.settings.FollowRotation,
		FilterRotation:       h.settings.FilterRotation,
		InstalledOnly:        h.settings.InstalledOnly,
		ScanNeoGeoFolder:     h.settings.ScanNeoGeoFolder,
		ShowDeprecated:       h.settings.ShowDeprecated,
		VersionCounts:        h.settings.VersionCounts,
		Mature:               h.settings.Mature,
		ShowNonArcade:        h.settings.ShowNonArcade,
		ArcadeIntro:          h.settings.ArcadeIntroPending,
		ArcadeBack:           h.arcadeBack,
		ViewsOff:             h.settings.ViewsOff,
		GenreViewsOn:         h.settings.GenreViewsOn,
		NeoGeoSupport:        true,
		NeoGeoView:           h.settings.NeoGeoView,
		RecentLaunches:       h.state.Recents,
		LastSort:             h.settings.LastSort,
		DefaultSort:          h.settings.DefaultSort,
		OpenAtBoot:           h.settings.OpenAtBoot,
		ReturnAfterGame:      h.settings.ReturnAfterGame,
		ExitChord:            h.settings.ExitChord,
		TitleFont:            h.settings.TitleFont,
		ListShot:             h.settings.ListShot,
		DateFormat:           h.settings.DateFormat,
		LastControlID:        h.state.LastControlID,
		ListLayout:           h.settings.ListLayout,
		ButtonLabels:         h.settings.ButtonLabels,
		OKButtons:            h.settings.OKButtons,
		Members:              h.settings.Members,
		Canvas:               h.settings.Canvas,
		MenuButton:           h.settings.MenuButton,
		FavoritesUnavailable: h.favLoadFailed,
		Progress:             func() (int, int) { return h.img.Progress() },
		GameReturn:           neoGeoPilot,
		Launcher:             func() bool { return !neoGeoPilot && launcherEnabled() },
		CanUpdateApp:         func() bool { return !neoGeoPilot && updater.CanUpdateApp(card) },
		Status:               h.cardStatus,
		CardCheckMessage:     h.cardCheckMessage,
		CheckLaunch:          h.checkProvisionalLaunch,
		Alternatives:         h.alternatives,
		AltCore:              func(p string) string { return h.altCores[p] },
		VersionCore:          h.versionCore,
		AltSetname:           func(p string) string { return h.altSets[p] },
		Versions:             h.state.Versions,
		Exists: func(rel string) bool {
			if backing, ok := mgl.GameBackingPath(rel); ok {
				rel = backing
			}
			_, err := os.Stat(filepath.Join(card, filepath.FromSlash(rel)))
			return err == nil
		},
		FileOwner: func(k string) string { return h.owners[k] },
		ROMIssue: func(rel string, fresh bool) (string, bool) {
			r := h.roms.Check(rel, fresh)
			return r.Text, r.Block
		},
		ROMKnown: func(rel string) (string, bool, bool) {
			r, ok := h.roms.Known(rel)
			return r.Text, r.Block, ok
		},
		ROMProgress:     h.roms.Progress,
		ROMList:         cardRelative(card, h.romList),
		Launch:          h.requestLaunch,
		Quit:            h.stop,
		Version:         buildinfo.String(),
		Support:         h.supportHooks(),
		FavChanged:      func() { h.favDirty = true },
		FiltersChanged:  func() { h.dirty = true },
		VersionChanged:  func() { h.dirty = true },
		RecentsChanged:  func() { h.dirty = true },
		SettingsChanged: func() { h.setDirty = true },
		Action: func(kind, arg string) {
			lg.Printf("action: %s %s", kind, arg)
			if neoGeoPilot && (kind == "launcher" || strings.HasPrefix(kind, "update")) {
				h.a.Notice("Not available in the separate Neo Geo test build", 6*time.Second)
				return
			}
			if kind == "canvas" {
				h.canvasDue = time.Now().Add(200 * time.Millisecond)
				return
			}
			if kind == "update-restart" {
				h.requestUpdateRestart(arg)
				return
			}
			if kind == "update" {
				h.startUpdate(arg)
				return
			}
			if kind == "update-cancel" {
				go h.cancelUpdate(arg)
				return
			}
			if kind == "update-dismiss" {
				h.dismissUpdate(arg)
				return
			}
			if kind == "rotation" {
				h.settings.Rotation = arg
				h.setDirty = true
			}
			if kind == "refresh" {
				h.requestCheck()
			}
			if kind == "rescan" {
				h.manualScan = true
				h.requestScan()
			}
			if kind == "scan-neogeo-folder" {
				h.setScanNeoGeoFolder(arg == "on")
			}
			if kind == "prefetch" {
				h.settings.Prefetch = arg == "on"
				h.setDirty = true
				h.img.SetPrefetch(picsFor(h.a.Data()), h.settings.Prefetch)
			}
			if kind == "clearimg" {
				go h.img.ClearCache()
			}
			if kind == "launcher" {
				if arg == "on" {
					if err := launcherEnable(); err != nil {
						lg.Printf("launcher: %v", err)
						h.a.Notice("could not enable: "+err.Error(), 6*time.Second)
						return
					}
					launcherStart()
				} else {
					if err := launcherDisable(); err != nil {
						lg.Printf("launcher: %v", err)
						h.a.Notice("could not disable: "+err.Error(), 6*time.Second)
						return
					}
					launcherStop()
				}
			}
		},
	}
	cfg.AccessMonth = access.Load(root)
	cfg.ShowBetaFeatures = h.settings.ShowBetaFeatures
	h.configureControls(&cfg, root)
	cfg.ForgetCode = func() (access.Month, error) { return access.Forget(root) }
	cfg.UnlockCode = func(code string) (access.Month, error) { return access.Unlock(root, code) }
	cfg.AccessChanged = func(month access.Month, showBeta bool) {
		h.settings.ShowBetaFeatures = showBeta
		h.romReportMu.Lock()
		defer h.romReportMu.Unlock()
		h.romList = romListPath(root, month, showBeta)
		h.a.SetROMList(cardRelative(card, h.romList))
		h.dirty = true
	}
	var seen *data.SeenRecord
	if hasState && (len(h.state.Seen.Cur) > 0 || h.state.Seen.T != "") {
		seen = &h.state.Seen
	}
	h.a = app.New(cfg, ds, seen)
	if h.savedCard != nil {
		h.a.SetHiddenSources(h.savedCard.Hidden, h.savedCard.INIFound)
	}
	h.loadSupporters()
	h.a.StartSplash()
	h.a.EnablePageTransitions()
	h.a.EnableRenderAhead()
	h.dirty = true // persist the new visit even without input
	h.initUpdates()
	h.a.SetPrefetch(h.settings.Prefetch)
	// Keep the user's filter choices alongside the startup sort preference.
	// The old Favorites filter is now represented by the main Favorites mode.
	// Avoid retaining an invisible narrowing after removing its filter section.
	if h.state.Filters.FavOnly {
		h.state.Filters.FavOnly = false
		h.a.SetSort(data.SortFavorites)
	}
	h.a.SetFilters(h.state.Filters)
	if resume && len(h.state.Recents) > 0 {
		// Return after game: the launcher reopened us; land on the game,
		// in the view it was launched from when the starting view lacks it.
		if !h.a.ResumeAt(h.state.Recents[0]) {
			lg.Printf("resume: %s is not in the list; staying at the top", h.state.Recents[0].K)
		}
	}
	h.a.SetNet("")
	if ini.Found && !ini.AnalogVisible() && !hasState { // first run only: HDMI users need nothing
		if ini.DirectVideoAuto() { // MiSTercade's INI: the cabinet never sees this without vga_scaler
			h.a.Notice("JAMMA cab? add vga_scaler=1 + video_mode under [Menu], see README", 20*time.Second)
		} else {
			h.a.Notice("CRT only? add direct_video=1 under [Menu] or [MisterZine], see README", 20*time.Second)
		}
	}
	if h.favLoadFailed {
		h.a.Notice(app.FavoritesUnavailableNotice, 12*time.Second)
	}
	h.present()
	lg.Printf("first frame at %v", time.Since(t0).Round(time.Millisecond))
	logLaunchStage(lg, "first frame", time.Time{})

	h.debugEnabled = debugAddr != ""
	h.fb.MeasureTiming = h.debugEnabled
	if debugAddr != "" {
		if debugsrv.Serve(debugAddr, debugsrv.Hooks{
			Run:    h.runOnUI,
			Inject: func(ev platform.Event) { h.events <- ev },
			Shot:   func() *image.RGBA { return h.a.Logical() },
			State: func() any {
				return map[string]any{
					"detail_frames": h.detailFrames,
					"layout_frames": h.layoutFrames,
					"page_frames":   h.pageFrames, "page_transitions": h.a.PageTransitions(),
					"version": buildinfo.String(), "screen": h.a.Screen().String(), "locked": h.a.Locked(), "cursor": h.a.CursorKey(),
					"canvas": h.a.Canvas(), "applied_canvas": h.appliedCanvas,
					"sort": h.a.Sort().String(), "rows": len(h.a.Data().Rows), "fb": h.fb.Geometry().String(),
					"search": h.a.Search(), "filters": h.a.Filters(), "rotation": h.a.Rotation().String(), "inset": fmt.Sprint(h.a.Inset()), "devices": h.input.Devices(),
					"sysfs": mister.SysfsMode(), "uptime": time.Since(t0).String(), "frames": h.stats.String(), "cadence": h.stats.Cadence(), "saver": h.a.SaverStats(), "saver_blank_frames": h.saverBlankFrames, "saver_misses": h.saverMisses,
					"update":       h.a.UpdateState(),
					"mem":          memStats(),
					"video":        h.a.VideoStats(),
					"video_decode": h.img.VideoStats(),
					"screensaver":  h.a.Screensaver(), "screensaver_active": h.a.ScreensaverActive(), "saver_style": h.a.SaverStyle(), "saver_info": h.a.SaverInfo(),
					"title_font": h.a.TitleFont(), "list_shot": h.a.ListShot(), "date_format": h.a.DateFormat(), "button_labels": h.a.ButtonLabels(),
				}
			},
			Quit: h.stop,
			Goto: func(k string) { h.a.MoveToKey(k); h.present() },
			Launch: func() {
				h.stats.buckets = nil // the cadence now describes this run
				h.a.PreviewLaunchCab()
				h.present()
			},
			Saver: func(q url.Values) any {
				l := h.a.SaverLook()
				for name, p := range map[string]*int{"knee": &l.Knee, "gain": &l.Gain, "shade": &l.Shade, "div": &l.BlurDiv, "passes": &l.Passes, "dither": &l.Dither, "bits": &l.Bits, "cell": &l.Cell} {
					if n, err := strconv.Atoi(q.Get(name)); err == nil {
						*p = n
					}
				}
				h.a.SetSaverLook(l)
				if v := q.Get("saver"); v == "on" || v == "off" {
					h.a.SaverDemo(v == "on")
				}
				h.present()
				return map[string]any{"look": h.a.SaverLook(), "active": h.a.ScreensaverActive()}
			},
			Log: filepath.Join(root, "log.txt"),
		}, lg) {
			h.a.Notice("Remote debug enabled", 8*time.Second)
		}
	}

	// the pad's menu button: Main takes the screen back and grabs the
	// input devices; a probe every half second notices (it opens every
	// input node and costs tens of milliseconds, so it runs off the UI
	// goroutine, and no oftener: the screen is Main's by then anyway)
	h.lostCh = make(chan struct{}, 1)
	go func() {
		for {
			select {
			case <-h.quit:
				return
			case <-time.After(500 * time.Millisecond):
			}
			if h.input.ScreenLost() {
				select {
				case h.lostCh <- struct{}{}:
				default:
				}
				return
			}
		}
	}()

	// card scan: cores, MRA presence, then alternatives
	h.requestScan()

	// freshness: first check a few seconds after boot (three TLS handshakes
	// cost a Cortex-A9 most of a second, better spent on the first frames
	// and the card scan), then every 30 minutes; while the clock is unset
	// (the first seconds after a cold boot, before NTP) or the last check
	// failed, every 15 seconds instead
	go func() {
		wait := 2500 * time.Millisecond
		for {
			select {
			case <-h.quit:
				return
			case <-time.After(wait):
			}
			h.runOnUI(func() {
				if !time.Now().Before(h.nextCheck) {
					h.requestCheck()
				}
				if !h.updateRunning && !h.updatePending {
					h.requestAppCheck()
				}
			})
			wait = 15 * time.Second
		}
	}()

	// the loop
	for {
		var tick <-chan time.Time
		next := h.a.NextTick()
		wait := 250 * time.Millisecond
		if !h.canvasDue.IsZero() {
			wait = min(wait, time.Until(h.canvasDue))
		}
		if !next.IsZero() {
			if d := time.Until(next); d < wait {
				wait = d
			}
		}
		if wait < 0 {
			wait = 0
		}
		tick = time.After(wait)
		select {
		case <-h.quit:
			h.saveAll(true)
			return 0
		case s := <-h.sig:
			lg.Printf("signal %v", s)
			h.stop()
			h.saveAll(true)
			return 130
		case ev := <-h.events:
			h.handleEvent(ev)
			h.drainEvents()
		case f := <-h.uiRun:
			f()
		case u := <-h.updates:
			h.receiveUpdate(u)
		case s := <-h.netCh:
			h.a.SetNet(s)
			h.img.SetOffline(s == "no connection")
		case <-h.img.Ready():
			h.a.Invalidate()
		case <-h.roms.Ready():
			h.a.ROMChanged()
		case <-h.img.ProgressReady():
			if h.a.Screen() == app.ScreenOptions {
				h.a.Invalidate()
			}
		case r := <-h.scanCh:
			h.receiveScan(r)
		case <-h.lostCh:
			lg.Printf("Main took the screen back (menu button): leaving")
			h.stop()
			continue
		case <-tick:
		}
		if h.canvasReady() && !h.stopRequested.Load() && h.launch == "" {
			if !h.applyCanvasChange() {
				return 3
			}
		}
		h.retryScan(time.Now())
		if !h.sweepDue.IsZero() && !time.Now().Before(h.sweepDue) {
			h.sweepDue = time.Time{}
			h.sweepROMs()
		}
		h.a.Tick(time.Now())
		h.present()
		if h.a.Repeating() {
			// a held key: run at the framebuffer's pace until it is released,
			// nothing else (saves, checks) gets between two frames
			h.frameLoop()
		} else if h.a.SaverRunning() {
			h.saverLoop()
		} else if h.a.ControlsAnimating() || h.a.OptionSamplesRunning() || h.a.PageTransitionRunning() || h.a.LayoutTransitionRunning() || h.a.DetailScrollRunning() || h.a.MarqueeRunning() || h.a.ListScrollRunning() || h.a.LaunchCabRunning() {
			h.optionSampleLoop()
		}
		h.autosave(time.Now(), false)
		if h.restartRequested {
			h.saveAll(true)
			if h.pendingSave() {
				h.restartRequested = false
				h.a.Notice("Could not save settings; restart postponed", 8*time.Second)
				continue
			}
			return h.restartApp()
		}
		if h.launch != "" {
			h.saveAll(true)
			return h.doLaunch()
		}
	}
}

// betaLock is the lock screen's code check for a Patreon beta build still
// waiting for this batch's code, which then opens on the lock screen; nil
// when the app may open (the free build, a beta without a code, a batch
// unlocked on this card). The receipt goes beside settings.json.
func betaLock(root string, lg *log.Logger) func(code string) error {
	err := beta.Check(root)
	if err == nil {
		return nil
	}
	lg.Printf("beta: locked (%v)", err)
	return func(code string) error {
		err := beta.Unlock(root, code)
		lg.Printf("beta: unlock: %v", err)
		return err
	}
}

// handleEvent feeds one input event to the app (the screenshot key is the
// host's own).
func (h *host) handleEvent(ev platform.Event) {
	h.recordSupportInput(ev)
	if h.debugEnabled {
		h.lg.Printf("input: %v %s +%dms %s", ev.Key, map[bool]string{true: "down", false: "up"}[ev.Pressed], ev.At.Sub(h.lastEv).Milliseconds(), ev.Source)
		h.lastEv = ev.At
	}
	if ev.Key == platform.KeyScreenshot {
		if ev.Pressed {
			if os.Getenv(menuLeaseEnv) == "1" {
				// Zaparoo disables Main's OSD keys during a console lease, so
				// keep the normal menu-session F12 exit in the app itself.
				h.stop()
			} else {
				h.screenshot()
			}
		}
		return
	}
	h.a.Handle(ev)
}

func (h *host) drainEvents() {
	for {
		select {
		case ev := <-h.events:
			h.handleEvent(ev)
		default:
			return
		}
	}
}

// frameLoop runs while a key is held: every vertical blank, take the input
// that arrived, move at most one step, paint, and copy the frame straight
// in (the wait for vsync already happened). Pictures that land are painted
// within the same frame budget; nothing else runs.
func (h *host) frameLoop() {
	// the ROM sweep waits for the motion to end (it has no picture to
	// land); the decoder shares the memory bus and the GC with us: quiet
	// it once the key really repeats (a tap leaves it working on the
	// neighbours)
	h.roms.SetPaused(true)
	defer h.roms.SetPaused(false)
	scan.Motion.SetPaused(true) // and so does the card scan
	defer scan.Motion.SetPaused(false)
	paused := false
	var t0 time.Time
	if h.debugEnabled {
		t0 = time.Now()
	}
	iters, p0, late := 0, h.stats.n, 0
	var longWait time.Duration
	longWaits := 0
	defer func() {
		if paused {
			h.img.SetPaused(h.a.PageTransitionRunning())
		}
		if h.a.Screen() != app.ScreenDetails {
			h.a.Invalidate()
		}
		if d := time.Since(t0); h.debugEnabled && d > time.Second {
			h.lg.Printf("frame loop: %d frames in %s (%.1f/s), %d presents, %d over budget, %d vsync waits over 20ms (max %s)", iters, d.Round(time.Millisecond), float64(iters)/d.Seconds(), h.stats.n-p0, late, longWaits, longWait.Round(100*time.Microsecond))
		}
	}()
	for h.a.Repeating() {
		if h.canvasReady() {
			return
		}
		iters++
		h.drainEvents()
		select {
		case <-h.quit:
			return
		default:
		}
		if !h.a.Repeating() {
			return
		}
		// paint first, then copy right after the vertical blank: the copy
		// runs ahead of the beam, so the single buffer never tears
		t := time.Now()
		wasDetail := h.a.DetailScrollRunning()
		h.a.Frame(t)
		if !paused && h.a.RepeatActive() {
			paused = true
			h.img.SetPaused(true)
		}
		wasPage := h.a.PageTransitionRunning() || h.a.LaunchCabRunning()
		frame, dirty := h.a.Paint()
		var paint time.Duration
		if h.debugEnabled {
			paint = time.Since(t)
			t = time.Now()
		}
		h.fb.WaitVSync()
		if h.debugEnabled {
			w := time.Since(t)
			longWait = max(longWait, w)
			if w > 20*time.Millisecond {
				longWaits++
			}
		}
		if dirty != nil {
			if h.debugEnabled {
				t = time.Now()
			}
			h.fb.PresentWait(frame, dirty, false)
			if h.debugEnabled {
				cp := time.Since(t)
				h.stats.add(paint, 0, cp, t)
				h.recordPageFrame(wasPage || h.a.PageTransitionRunning() || h.a.LaunchCabRunning(), paint, 0, cp, t)
				h.recordDetailFrame(wasDetail, paint, 0, cp, t)
				if paint+cp > 16*time.Millisecond {
					late++
				}
			}
		}
		select {
		case <-h.lostCh:
			h.lg.Printf("Main took the screen back (menu button): leaving")
			h.stop()
			return
		default:
		}
	}
}

// optionSampleLoop drives previews, page wipes, detail scrolling and the
// version marquee at vertical blank.
// Keep servicing events and saves, and allow inactivity to start the screensaver.
func (h *host) optionSampleLoop() {
	h.roms.SetPaused(true) // the sweep and the card scan wait for the motion to end
	defer h.roms.SetPaused(false)
	scan.Motion.SetPaused(true)
	defer scan.Motion.SetPaused(false)
	for (h.a.ControlsAnimating() || h.a.OptionSamplesRunning() || h.a.PageTransitionRunning() || h.a.LayoutTransitionRunning() || h.a.DetailScrollRunning() || h.a.MarqueeRunning() || h.a.ListScrollRunning() || h.a.LaunchCabRunning()) && !h.a.Repeating() {
		if !h.pump() {
			return
		}
		now := time.Now()
		wasDetail := h.a.DetailScrollRunning()
		wasLayout := h.a.LayoutTransitionRunning()
		h.a.ListScrollFrame(now)
		h.a.DetailScrollFrame(now)
		h.a.MarqueeFrame(now)
		h.a.LayoutMotionFrame() // the layout motion: one step per blank
		h.a.Tick(now)
		// Input may have left the preview and armed key repeat. Paint that
		// selection before the loop condition hands control back to the host.
		h.a.OptionSampleFrame()
		wasPage := h.a.PageTransitionRunning() || h.a.LaunchCabRunning()
		frame, dirty := h.a.Paint()
		painted := time.Now()
		h.fb.WaitVSync()
		at := time.Now()
		if dirty != nil {
			h.fb.PresentWait(frame, dirty, false)
		}
		if h.debugEnabled {
			h.stats.add(painted.Sub(now), at.Sub(painted), time.Since(at), at)
			h.recordPageFrame(wasPage || h.a.PageTransitionRunning() || h.a.LaunchCabRunning(), painted.Sub(now), at.Sub(painted), time.Since(at), at)
			h.recordDetailFrame(wasDetail, painted.Sub(now), at.Sub(painted), time.Since(at), at)
			if dirty != nil {
				h.recordLayoutFrame(wasLayout || h.a.LayoutTransitionRunning(), painted.Sub(now), at.Sub(painted), time.Since(at), at)
			}
		}
		h.autosave(time.Now(), false)
	}
}

// saverLoop runs while the screensaver paints: a frame every second
// vertical blank, copied at the blank so the picture never tears and
// the lettering moves exactly one pixel per two refreshes. A 30 fps timer
// cannot promise that: its ticks drift against the blanks, and a paint
// that ends just after one waits for the next, a frame shown for three
// refreshes and then one for a single refresh, which reads as a hitch.
// Everything else the main loop serves (keys, the debug API, downloads,
// scans) is served between frames without blocking.
func (h *host) saverLoop() {
	frames, misses := 0, 0
	var lastCopy time.Time
	h.saverMisses, h.saverBlankFrames = 0, 0
	if h.debugEnabled {
		h.stats.buckets = nil // the cadence now describes this saver run
	}
	for h.a.SaverRunning() {
		if !h.pump() {
			return
		}
		if !h.a.SaverRunning() {
			return
		}
		t := time.Now()
		h.a.SaverFrame(t)
		frame, dirty := h.a.Paint()
		var paint time.Duration
		if h.debugEnabled {
			paint = time.Since(t)
			t = time.Now()
		}
		// the copy goes two refreshes after the last one: a paint that
		// finished inside one refresh waits out the next blank, so the
		// pace never doubles. Time decides, not a count of waits: a paint
		// that ran through a blank has no wait to count. At 60 Hz the
		// blanks after a copy fall at 17 and 33 ms (50 Hz: 20 and 40), so
		// 25 ms tells the first from the second either way.
		h.fb.WaitVSync()
		if !lastCopy.IsZero() && time.Since(lastCopy) < 25*time.Millisecond {
			h.fb.WaitVSync()
		}
		at := time.Now()
		if !lastCopy.IsZero() && at.Sub(lastCopy) > 45*time.Millisecond {
			misses++ // three refreshes or more: a hitch
		}
		lastCopy = at
		frames++
		if dirty != nil {
			h.fb.PresentWait(frame, dirty, false)
		}
		if h.debugEnabled {
			h.stats.add(paint, at.Sub(t), time.Since(at), at)
			h.saverMisses, h.saverBlankFrames = misses, frames
		}
	}
}

// pump serves what the main loop would between two saver frames, without
// blocking; false yields to shutdown or a pending display change.
func (h *host) pump() bool {
	if h.canvasReady() {
		return false
	}
	var imgReady, imgProgress <-chan struct{} // nil without a picture store (tests): never ready
	if h.img != nil {
		imgReady, imgProgress = h.img.Ready(), h.img.ProgressReady()
	}
	for i := 0; i < 16; i++ {
		select {
		case <-h.quit:
			return false
		case s := <-h.sig:
			// the main loop's case handles it (log, stop, save, exit code):
			// put it back and hand over. Left unread here, a SIGTERM during
			// the saver waited for a key (v1.0.25).
			select {
			case h.sig <- s:
			default:
			}
			return false
		case ev := <-h.events:
			h.handleEvent(ev)
		case f := <-h.uiRun:
			f()
		case u := <-h.updates:
			h.receiveUpdate(u)
		case s := <-h.netCh:
			h.a.SetNet(s)
			h.img.SetOffline(s == "no connection")
		case <-imgReady:
			h.a.Invalidate()
		case <-imgProgress:
			if h.a.Screen() == app.ScreenOptions {
				h.a.Invalidate()
			}
		case r := <-h.scanCh:
			h.receiveScan(r)
		case <-h.lostCh:
			h.lg.Printf("Main took the screen back (menu button): leaving")
			h.stop()
			return false
		default:
			return true
		}
	}
	return true
}

// closeQuit elects one shutdown caller without racing concurrent API/input exits.
func (h *host) closeQuit() bool {
	if !h.stopRequested.CompareAndSwap(false, true) {
		return false
	}
	close(h.quit)
	return true
}

func (h *host) stop() {
	if h.closeQuit() {
		// watchdog: whatever else happens, the console comes back
		go func() {
			time.Sleep(3 * time.Second)
			h.lg.Printf("shutdown watchdog fired: forcing exit")
			mister.RestoreAll()
			os.Exit(75)
		}()
	}
}

func (h *host) runOnUI(f func()) {
	done := make(chan struct{})
	select {
	case h.uiRun <- func() { f(); close(done) }:
	case <-h.quit:
		return
	}
	select {
	case <-done:
	case <-h.quit:
	}
}

func (h *host) present() {
	if !h.debugEnabled {
		frame, dirty := h.a.Paint()
		if dirty != nil {
			h.fb.Present(frame, dirty)
		}
		return
	}
	t0 := time.Now()
	wasPage := h.a.PageTransitionRunning() || h.a.LaunchCabRunning()
	wasDetail := h.a.DetailScrollRunning()
	wasLayout := h.a.LayoutTransitionRunning()
	frame, dirty := h.a.Paint()
	if dirty != nil {
		t1 := time.Now()
		h.fb.Present(frame, dirty)
		h.stats.add(t1.Sub(t0), h.fb.LastWait, time.Since(t1)-h.fb.LastWait, t1.Add(h.fb.LastWait))
		h.recordPageFrame(wasPage || h.a.PageTransitionRunning() || h.a.LaunchCabRunning(), t1.Sub(t0), h.fb.LastWait, time.Since(t1)-h.fb.LastWait, t1.Add(h.fb.LastWait))
		h.recordDetailFrame(wasDetail, t1.Sub(t0), h.fb.LastWait, time.Since(t1)-h.fb.LastWait, t1.Add(h.fb.LastWait))
		h.recordLayoutFrame(wasLayout || h.a.LayoutTransitionRunning(), t1.Sub(t0), h.fb.LastWait, time.Since(t1)-h.fb.LastWait, t1.Add(h.fb.LastWait))
		if d := time.Since(t0); d > 40*time.Millisecond && time.Since(h.slowLog) > 5*time.Second {
			h.slowLog = time.Now()
			h.lg.Printf("slow frame: paint %s, present %s", t1.Sub(t0).Round(time.Millisecond), time.Since(t1).Round(time.Millisecond))
		}
	}
}

func (h *host) loadFavorites() {
	var err error
	h.favs, err = store.LoadFavorites(filepath.Join(h.root, "favorites.json"))
	h.favLoadFailed = err != nil && !errors.Is(err, os.ErrNotExist)
	if h.favLoadFailed {
		h.lg.Printf("favorites: %v; editing and saving disabled for this session", err)
	}
}

// autosave runs only on the UI loop, outside held-key rendering. All kinds of
// pending edits arm it; a failed write remains pending and retries at a bounded
// pace, even if navigation continues.
func (h *host) autosave(now time.Time, stateChanged bool) {
	if stateChanged {
		h.dirty = true
		if !h.saveRetry {
			h.saveAt = now.Add(500 * time.Millisecond)
		}
	}
	if !h.pendingSave() {
		return
	}
	if h.saveAt.IsZero() {
		h.saveAt = now.Add(500 * time.Millisecond)
	}
	if now.Before(h.saveAt) {
		return
	}
	h.saveAll(false)
	h.saveRetry = h.pendingSave()
	if h.saveRetry {
		h.saveAt = now.Add(5 * time.Second)
	} else {
		h.saveAt = time.Time{}
	}
}

func (h *host) pendingSave() bool {
	return h.dirty || h.setDirty || (h.favDirty && !h.favLoadFailed)
}

func (h *host) saveAll(final bool) {
	if h.a != nil && h.a.Locked() {
		// the lock screen changes nothing, and quitting from it is not a
		// visit: the since-visit marks wait for the unlock
		return
	}
	if h.dirty || final {
		st := store.State{Schema: 1,
			LastControlID: h.a.LastControlID(),
			LastOpen:      h.now().UTC().Format(time.RFC3339), DataHash: h.a.Data().Hash, Filters: h.a.Filters(), Versions: h.a.Versions(), Recents: h.a.Recents()}
		if s := h.a.Seen(); s != nil {
			st.Seen = s.State
		}
		if err := store.Save(filepath.Join(h.root, "state.json"), st); err != nil {
			h.lg.Printf("state: %v", err)
			h.dirty = true
		} else {
			h.dirty = false
		}
	}
	if !h.favLoadFailed && (h.favDirty || final) {
		h.favs.Apply(h.a.FavoriteSet(), h.now())
		if err := store.Save(filepath.Join(h.root, "favorites.json"), h.favs); err != nil {
			h.lg.Printf("favorites: %v", err)
			h.favDirty = true
		} else {
			h.favDirty = false
		}
	}
	if h.setDirty || final {
		h.settings.InsetX, h.settings.InsetY = h.a.Inset()
		h.settings.Inset = h.settings.InsetX
		h.settings.Scroll = h.a.ScrollSpeed()
		h.settings.SmoothScrollDisabled = !h.a.SmoothScrolling()
		h.settings.HoldDelay = h.a.HoldDelay()
		h.settings.Screensaver = h.a.Screensaver()
		h.settings.SaverDisabled = !h.a.SaverEnabled()
		h.settings.TransitionsDisabled = !h.a.PageTransitions()
		h.settings.LaunchTransition = h.a.LaunchTransition()
		h.settings.SaverStyle = h.a.SaverStyle()
		h.settings.SaverBright = h.a.SaverBright()
		h.settings.SaverDim = h.a.SaverDim()
		h.settings.SaverInfo = h.a.SaverInfo()
		h.settings.SaverCard, h.settings.SaverRotation, h.settings.SaverFavorites, h.settings.SaverResolution = h.a.SaverFilters()
		h.settings.RememberSort = h.a.RememberSort()
		h.settings.FollowRotation = h.a.FollowRotation()
		h.settings.FilterRotation = h.a.FilterRotation()
		h.settings.InstalledOnly = h.a.InstalledOnly()
		h.settings.ShowDeprecated = h.a.ShowDeprecated()
		h.settings.VersionCounts = h.a.VersionCounts()
		h.settings.Mature = h.a.Mature()
		if h.settings.Mature == app.MatureHide {
			h.settings.Mature = "" // the default stays out of settings.json
		}
		h.settings.ShowNonArcade = h.a.ShowNonArcade()
		h.settings.ArcadeIntroPending = h.a.ArcadeIntroPending()
		if h.arcadeBack && !h.a.ArcadeBackPending() {
			h.settings.ArcadeBackAsked = true // answered, either way: never again
		}
		h.settings.ViewsOff = h.a.ViewsOff()
		h.settings.GenreViewsOn = h.a.GenreViewsOn()
		h.settings.NeoGeoView = h.a.NeoGeoView()
		h.settings.LastSort = h.a.Sort()
		h.settings.DefaultSort = h.a.DefaultView()
		h.settings.OpenAtBoot = h.a.OpenAtBoot()
		h.settings.ReturnAfterGame = h.a.ReturnAfterGame()
		h.settings.ExitChord = h.a.ExitChord()
		h.settings.TitleFont = h.a.TitleFont()
		h.settings.ListShot = h.a.ListShot()
		h.settings.DateFormat = h.a.DateFormat()
		h.settings.ListLayout = h.a.ListLayout()
		h.settings.ButtonLabels = h.a.ButtonLabels()
		h.settings.OKButtons = h.a.OKButtons()
		h.settings.Members = h.a.MembersSettings()
		h.settings.ShowBetaFeatures = h.a.ShowBetaFeatures()
		h.settings.Canvas = h.a.Canvas()
		h.settings.MenuButton = h.a.MenuButton()
		if err := store.Save(filepath.Join(h.root, "settings.json"), h.settings); err != nil {
			h.lg.Printf("settings: %v", err)
			h.setDirty = true
		} else {
			h.setDirty = false
		}
	}
}

// cleanup restores the machine; safe to call twice.
func (h *host) cleanup() {
	if h.troubleshooting.capture != nil {
		h.finishSupport(true)
	}
	if h.input != nil {
		h.input.Close()
		h.input = nil
	}
	if h.fb != nil {
		h.fb.CloseRestore(h.cmd, h.launch == "")
		h.fb = nil
	}
	if h.console != nil {
		h.console.Restore()
		h.console = nil
	}
	if h.img != nil {
		h.img.Close()
		h.img = nil
	}

}

// requestLaunch validates while the app can still show an error. In particular,
// Start before a scan finishes must not turn a missing core into a silent exit.
func (h *host) requestLaunch(target string) {
	abs, err := h.prepareLaunch(target)
	message := "Cannot launch: target missing or invalid"
	if err == nil {
		message = "Cannot launch: MiSTer not ready"
		err = h.cmd.Available()
	}
	if err != nil {
		h.lg.Printf("launch %q: %v", target, err)
		h.supportLaunchResult(message, err)
		h.a.Notice(message, 8*time.Second)
		return
	}
	h.launch = abs
	h.supportLaunchResult("Target found; preparing launch", nil)
	h.stop()
}

func (h *host) doLaunch() int {
	// Restore the old framebuffer before Main starts writing a new core's frame.
	h.cleanup()
	marker := filepath.Join(h.root, "launched")
	if err := os.WriteFile(marker, []byte(h.launch+"\n"), 0644); err != nil {
		h.lg.Printf("launch marker: %v", err)
		h.supportLaunchResult("Could not prepare launch", err)
		return 1
	}
	if neoGeoPilot && (h.settings.ReturnAfterGame || h.settings.ExitChord != "") {
		if err := startPilotWatch(); err != nil {
			h.lg.Printf("test return helper: %v", err)
			os.Remove(marker)
			return 1
		}
	}
	if err := h.cmd.Send("load_core " + h.launch); err != nil {
		h.lg.Printf("launch: %v", err)
		h.supportLaunchResult("Launch command failed", err)
		os.Remove(marker)
		return 1
	}
	h.lg.Printf("launch requested: %s (handed to MiSTer)", h.launch)
	h.supportLaunchResult("Command sent; game startup not verified", nil)
	return 0
}

func (h *host) loadData() ([]data.Row, data.Meta, string) {
	cache := filepath.Join(h.root, "cache")
	if b, err := os.ReadFile(filepath.Join(cache, "data.json")); err == nil {
		if rows, err := data.DecodeRows(bytes.NewReader(b)); err == nil && len(rows) > 0 {
			var meta data.Meta
			if mb, err := os.ReadFile(filepath.Join(cache, "meta.json")); err == nil {
				meta, _ = data.DecodeMeta(bytes.NewReader(mb))
			}
			// Each cache file is replaced atomically. A power cut between
			// the two renames can leave yesterday's hash on today's rows.
			if meta.Hash == "" || fmt.Sprintf("%x", sha256.Sum256(b)) == meta.Hash {
				return rows, meta, "cache"
			}
			h.lg.Printf("cache: data.json does not match meta.json; using the embedded catalogue")
		} else if err != nil {
			h.lg.Printf("cache: %v", err)
			os.Rename(filepath.Join(cache, "data.json"), filepath.Join(cache, "data.json.bad"))
		}
	}
	rows, meta, err := snapshot.Load()
	if err != nil {
		h.lg.Printf("snapshot: %v", err)
		return nil, data.Meta{}, "nothing"
	}
	return rows, meta, "snapshot"
}

// clockTrusted re-checks the clock: it starts at 1970 on a cold boot and
// jumps once NTP answers, at which point relative times and the network
// label make sense again.
func (h *host) clockTrusted() bool {
	if h.clock.Trusted {
		return true
	}
	if !h.dataUpdated.IsZero() && h.now().After(h.dataUpdated.Add(-24*time.Hour)) {
		h.trustClock()
		h.lg.Printf("clock: now set")
	}
	return h.clock.Trusted
}

// check runs a freshness check off the UI goroutine.
func (h *host) check(current string, trusted bool) {
	defer h.runOnUI(h.finishCheck)

	if !trusted {
		// the clock is still unset: TLS will fail, but a plain HTTP answer
		// tells the time, so relative dates work before NTP does
		if t, err := h.client.ServerTime(context.Background()); err == nil {
			h.timeSample.Store(&serverClockSample{wall: t, local: time.Now()})
			h.lg.Printf("clock: from the site's Date header, %v ahead of the system clock", t.Sub(time.Now()).Round(time.Second))
			trusted = true
			h.runOnUI(h.trustClock)
		} else {
			h.lg.Printf("clock: %v", err)
		}
	}
	fr, err := h.client.Check(context.Background(), current)
	if err != nil {
		h.lg.Printf("check: %v", err)
		if !trusted {
			h.sendNet("") // the clock is not set yet: nothing to tell the user
		} else if errors.Is(err, fetch.ErrOffline) {
			h.sendNet("no connection")
		} else {
			h.sendNet("check failed")
		}
		h.checkFailed.Store(true)
		return
	}
	h.checkFailed.Store(false)
	h.runOnUI(func() {
		if h.clockTrusted() {
			h.a.SetCatalogChecked(h.now())
		}
	})
	h.checkSupporters()
	// before the swap below, so new rows (a new source's, typically) come in
	// with their names; tables that change alone relabel the rows in place
	tablesChanged := h.checkTables()
	if !fr.Changed {
		h.lg.Printf("check: current (%.8s)", fr.Meta.Hash)
		h.sendNet("")
		h.runOnUI(func() {
			if tablesChanged {
				h.relabel()
			}
		})
		return
	}
	h.lg.Printf("check: new data %.8s, %d rows", fr.Meta.Hash, len(fr.Rows))
	h.runOnUI(func() { h.swap(fr) })
}

func (h *host) saveCatalogue(fr *fetch.Fresh) {
	cache := filepath.Join(h.root, "cache")
	if err := store.WriteAtomic(filepath.Join(cache, "data.json"), fr.RawData); err != nil {
		h.lg.Printf("cache: %v (meta.json left as it was)", err)
	} else if err := store.WriteAtomic(filepath.Join(cache, "meta.json"), fr.RawMeta); err != nil {
		h.lg.Printf("cache: %v", err)
	}
}

// checkSupporters refreshes the Credits page's Patreon supporters after a
// catalogue check has shown the site reachable: the file is tiny, so it
// is fetched whole and kept only when its bytes differ from the cache.
func (h *host) checkSupporters() {
	b, err := h.client.Supporters(context.Background())
	if err != nil {
		h.lg.Printf("supporters: %v", err)
		return
	}
	path := filepath.Join(h.root, "cache", "supporters.json")
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, b) {
		return
	}
	s, err := app.DecodeSupporters(b)
	if err != nil {
		h.lg.Printf("supporters: %v", err)
		return
	}
	if err := store.WriteAtomic(path, b); err != nil {
		h.lg.Printf("supporters: %v", err)
	}
	h.lg.Printf("supporters: %d current, %d past", len(s.Current), len(s.Past))
	h.runOnUI(func() { h.a.SetSupporters(s) })
}

// checkTables refreshes the site's source and core tables (app.json) the
// way checkSupporters does, and reports whether new ones were installed.
// A file that does not decode leaves the tables in use as they are.
func (h *host) checkTables() bool {
	b, err := h.client.Tables(context.Background())
	if err != nil {
		h.lg.Printf("tables: %v", err)
		return false
	}
	path := filepath.Join(h.root, "cache", "app.json")
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, b) {
		return false
	}
	t, err := data.DecodeTables(b)
	if err != nil {
		h.lg.Printf("tables: %v", err)
		return false
	}
	if err := store.WriteAtomic(path, b); err != nil {
		h.lg.Printf("tables: %v", err)
	}
	data.SetTables(t)
	h.lg.Printf("tables: %d sources, %d core names from the site", len(t.Sources), len(t.CoreNames))
	return true
}

// loadTables installs the cached site tables at startup; without them the
// app keeps the tables built in by mzgen.
func (h *host) loadTables() {
	b, err := os.ReadFile(filepath.Join(h.root, "cache", "app.json"))
	if err != nil {
		return
	}
	if t, err := data.DecodeTables(b); err == nil {
		data.SetTables(t)
	} else {
		h.lg.Printf("tables cache: %v", err)
	}
}

// relabel re-ingests the rows after the site's tables changed on their own:
// the same rows in the same order, so the statuses still fit, now with the
// new source and core names, and a rescan so Installed only weighs the new
// databases.
func (h *host) relabel() {
	old := h.a.Data()
	if old == nil {
		return
	}
	h.a.SetData(data.Ingest(old.Rows, old.Hash, old.Updated), nil)
	h.requestScan()
	h.dirty = true
}

// loadSupporters installs the cached supporters list at startup; without
// one the app keeps its embedded snapshot.
func (h *host) loadSupporters() {
	b, err := os.ReadFile(filepath.Join(h.root, "cache", "supporters.json"))
	if err != nil {
		return
	}
	if s, err := app.DecodeSupporters(b); err == nil {
		h.a.SetSupporters(s)
	} else {
		h.lg.Printf("supporters cache: %v", err)
	}
}

// Keep browsing the current rows, versions and install statuses together
// until a scan of the new catalogue can replace all three.
func (h *host) swap(fr fetch.Fresh) {
	if fr.Meta.Hash == h.a.Data().Hash {
		h.pendingCatalogue.Store(nil) // the site reverted an update that was still being scanned
	} else {
		h.pendingCatalogue.Store(&fr)
	}
	h.requestScan()
	h.a.SetNet("")
}

type scanResult struct {
	catalogue *fetch.Fresh // nil for a scan of the catalogue already on screen
	index     *scan.Index
	status    []data.Status
	owners    map[string]string // rows whose MRA path holds another row's file (scan.Statuses)
	gen       string            // displayed generation when the scan was requested
	alts      map[string][]string
	notice    string
	final     bool // alternatives pass finished, including an empty result
	// rows is set on the final pass when the card's local rows changed: the
	// catalogue rows followed by the new local rows, which the statuses then
	// index into; nextGen is their generation. nil when nothing changed.
	rows    []data.Row
	nextGen string
	// moves are the keys of local rows this scan dropped because the card
	// now runs their game from the catalogue, mapped to the catalogue row
	// that took over (data.LocalTakeovers).
	moves map[string]string
	// hidden are the sources without a Downloader database in the card's
	// downloader.ini; iniFound is whether that file was read at all.
	hidden      map[string]bool
	iniFound    bool
	sourceFiles []data.SourceFile
	// diag is the final pass's account of the card for the report: its
	// totals and every file or folder that is no row, with the reason.
	diag *scanDiag
	// altCores are the own cores of the versions that run on another core
	// than their row's, or sit outside the _alternatives folders
	altCores map[string]string
	altSets  map[string]string // the same versions' setnames
	// access is the catalogue's word on each core, read against this
	// scan's cores; the final pass hands it to the ROM check
	access *scan.CoreAccess
	// complete is set on a final pass that read both walks without error,
	// so a local row it does not list is really not on the card
	complete bool
}

// scanDiag is what a card scan found, kept for Troubleshooting -> Send a
// report.
type scanDiag struct {
	lines []string
	files []report.File
}

// maxGoneLines caps goneLines: a folder deleted during the scan can leave
// many entries behind, and one line per entry says little after the first.
const maxGoneLines = 20

// goneLines names the files and folders a scan found listed but gone (see
// scan.GoneReason), for the report's card scan section.
func goneLines(files, dirs []scan.Skipped) []string {
	var paths []string
	for _, s := range files {
		if s.Gone {
			paths = append(paths, s.Path)
		}
	}
	for _, d := range dirs {
		if d.Gone {
			paths = append(paths, d.Path+"/")
		}
	}
	var lines []string
	for i, p := range paths {
		if i == maxGoneLines {
			lines = append(lines, fmt.Sprintf("... and %d more listed but gone", len(paths)-i))
			break
		}
		lines = append(lines, "listed but gone: "+p)
	}
	return lines
}

type scanRequest struct {
	displayed    *data.Dataset
	catalogue    *fetch.Fresh
	savedLocals  bool
	scanFolder   bool
	hasInventory bool
}

// scan reads the card off the UI goroutine: cores and MRA stats first (fast),
// alternatives and the local walk after (slow the first time). A downloaded
// catalogue is scanned separately from the dataset still on screen.
func (h *host) scan(req scanRequest) {
	// a thread of its own, below the UI's priority, so the walks and the
	// core hashing never take a core from a frame (the thread ends with
	// this goroutine: never unlocked)
	runtime.LockOSThread()
	scan.LowerThreadPriority()
	t0 := time.Now()
	ds, fresh := req.displayed, req.catalogue
	scanFolder := req.scanFolder
	rows, ncat, gen, hash, feedAt := ds.Rows, ds.NCat, ds.Gen, ds.Hash, ds.Updated
	if fresh != nil {
		rows = data.MergeLocal(fresh.Rows, ds.Rows[ncat:])
		ncat, hash = len(fresh.Rows), fresh.Meta.Hash
		gen = data.Generation(hash, rows[ncat:])
		feedAt, _ = data.ParseMetaTime(fresh.Meta.Updated)
		// With no earlier inventory, the new catalogue should still be
		// available offline even if this card cannot be read.
		if !req.hasInventory && fresh == h.pendingCatalogue.Load() {
			h.saveCatalogue(fresh)
		}
	}
	idx := scan.ScanCores(h.card)
	if scanFolder {
		idx.FindNeoGeoRBF(h.card)
	}
	idx.FeedAt = feedAt
	idx.HashCache = filepath.Join(h.root, "cache", "hashes.json")
	rows, pathsChanged := idx.ResolveCollections(h.card, filepath.Join(h.root, "cache", "collections.json"), rows)
	st, owners := scan.Statuses(h.card, idx, rows)
	downloader := scan.ScanDownloader(h.card)
	dbs, iniFound := downloader.DBs, downloader.Found
	hidden := data.HiddenSources(dbs)
	counts := map[data.Status]int{}
	for _, s := range st {
		counts[s]++
	}
	h.lg.Printf("scan: %d cores; current %d, outdated %d, likely outdated %d, undated %d, not found %d (%v)", len(idx.Cores),
		counts[data.StatusCurrent], counts[data.StatusOutdated], counts[data.StatusLikelyOutdated], counts[data.StatusFoundUndated], counts[data.StatusNotFound], time.Since(t0).Round(time.Millisecond))
	diag := &scanDiag{lines: []string{fmt.Sprintf("cores: %d; current %d, outdated %d, likely outdated %d, undated %d, not found %d (%v)", len(idx.Cores),
		counts[data.StatusCurrent], counts[data.StatusOutdated], counts[data.StatusLikelyOutdated], counts[data.StatusFoundUndated], counts[data.StatusNotFound], time.Since(t0).Round(time.Millisecond))}}
	if idx.Err != nil {
		h.lg.Printf("scan failed: %v", idx.Err)
		diag.lines = append(diag.lines, "scan failed: "+idx.Err.Error())
		r := scanResult{gen: ds.Gen, catalogue: fresh, notice: "Card scan failed", final: true, diag: diag}
		if fresh != nil && !req.hasInventory {
			r.rows, r.nextGen = rows, gen
		}
		h.sendScan(r)
		return
	}
	// two sources ship one file name: the report says whose file it is
	shared := make([]string, 0, len(owners))
	for k := range owners {
		shared = append(shared, k)
	}
	sort.Strings(shared)
	for _, k := range shared {
		diag.lines = append(diag.lines, fmt.Sprintf("shared MRA path: %s holds %s's file", k, owners[k]))
	}
	diag.lines = append(diag.lines, fmt.Sprintf("downloader.ini found: %v; databases: %d", iniFound, len(dbs)))
	if !iniFound {
		h.lg.Printf("scan: no downloader.ini on the card; Sources: in INI hides nothing")
	} else {
		names := make([]string, 0, len(hidden))
		for src := range hidden {
			names = append(names, src)
		}
		sort.Strings(names)
		h.lg.Printf("scan: downloader.ini lists %d databases; sources without one: %v", len(dbs), names)
	}
	if fresh != h.pendingCatalogue.Load() {
		// A newer catalogue is queued. Let its scan do the remaining walks.
		h.sendScan(scanResult{gen: ds.Gen, catalogue: fresh, final: true})
		return
	}
	if fresh == nil && !idx.HasCollections() && !pathsChanged && !h.sendScan(scanResult{index: idx, status: st, owners: owners, gen: gen, hidden: hidden, iniFound: iniFound, sourceFiles: downloader.Files}) {
		return
	}
	t1 := time.Now()
	alts, skipped, goneDirs, err := scan.ScanAlternativesWithDirs(h.card, filepath.Join(h.root, "cache", "alts.json"))
	alts = idx.CollectionAlternatives(alts)
	// A skipped MRA is logged the first time its folder is read; later scans
	// reuse the cache and only repeat the count. An entry listed but gone is
	// never cached, so every scan names it again.
	for _, s := range skipped {
		if s.Fresh {
			h.lg.Printf("scan: skipped %s: %s", s.Path, s.Reason)
		}
	}
	for _, d := range goneDirs {
		h.lg.Printf("scan: skipped %s/: %s", d.Path, d.Reason)
	}
	if err != nil {
		h.lg.Printf("scan: %v", err)
	}
	unreadable := 0
	for _, s := range skipped {
		if !s.Gone {
			unreadable++
		}
	}
	if unreadable > 0 {
		h.lg.Printf("scan: %d alternatives; %d unreadable MRAs skipped (%v)", len(alts), unreadable, time.Since(t1).Round(time.Millisecond))
	} else {
		h.lg.Printf("scan: %d alternatives (%v)", len(alts), time.Since(t1).Round(time.Millisecond))
	}
	notice := ""
	if err != nil {
		notice = "Card scan incomplete"
	}
	// Local rows: the MRAs no catalogue row accounts for. Resolved against
	// the catalogue rows alone, so a file tied to a catalogue game is never
	// also a row of its own.
	t2 := time.Now()
	catalogue := rows[:ncat]
	// a patched set that names no parent joins its catalogue game as a
	// version; DiscoverLocal repeats this with the local walk's files in hand
	scan.InferParents(alts, nil, catalogue)
	resolved := h.familyCache.Resolve(h.card, alts, catalogue)
	// st[:ncat] is what the list shows for the catalogue: a row runs when
	// its core and its own MRA are on the card
	local := scan.DiscoverLocal(h.card, filepath.Join(h.root, "cache", "local.json"), catalogue, idx, st[:ncat], alts, scan.AttachedPaths(resolved), fetch.SnapService != "")
	for _, s := range local.Skipped {
		if s.Fresh {
			h.lg.Printf("scan: skipped %s: %s", s.Path, s.Reason)
		}
	}
	for _, d := range local.SkippedDirs {
		if d.Gone {
			h.lg.Printf("scan: skipped %s/: %s", d.Path, d.Reason)
		}
	}
	if local.Err != nil {
		h.lg.Printf("scan: local: %v", local.Err)
		notice = "Card scan incomplete"
	}
	neoGeo, menuErr, folderErr := h.scanNeoGeo(scanFolder)
	if menuErr != nil {
		local.Err = errors.Join(local.Err, menuErr)
		notice = "Card scan incomplete"
		h.lg.Printf("MGL scan: %v", menuErr)
		for _, r := range rows[ncat:] {
			if r.IsNeoGeoShortcut() && (scanFolder || !r.IsNeoGeoFile()) {
				local.Rows = append(local.Rows, r)
			}
		}
	} else {
		local.Rows = append(local.Rows, neoGeo.Rows...)
		for k, ps := range neoGeo.Alternatives {
			resolved[k] = ps
		}
	}
	if folderErr != nil {
		local.Err = errors.Join(local.Err, folderErr)
		notice = "Card scan incomplete"
		h.lg.Printf("Neo Geo folder: %v", folderErr)
	}
	h.lg.Printf("Neo Geo: %d games, %d shortcuts inspected", len(neoGeo.Rows), len(neoGeo.Entries))
	merged := data.MergeLocal(catalogue, local.Rows)
	nextGen := data.Generation(hash, merged[ncat:])
	h.lg.Printf("scan: %d MRAs outside the catalogue's folders, %d local rows (%v)", local.Files, len(merged)-ncat, time.Since(t2).Round(time.Millisecond))
	for k, ps := range local.Alts {
		resolved[k] = ps
	}
	// the catalogue games that run here offer their sets on other cores,
	// and their own sets outside the _alternatives folders, too
	idx.MergeCollectionVersions(resolved)
	offers, extra := scan.MergeVersions(resolved, local.Versions)
	diag.lines = append(diag.lines,
		fmt.Sprintf("alternatives: %d files, %d unreadable (%v)", len(alts), unreadable, t2.Sub(t1).Round(time.Millisecond)),
		fmt.Sprintf("local walk: %d MRAs read outside the catalogue's folders; %d local rows; %d catalogue files, %d versions of catalogue games; %d extra versions from %d files (%v)",
			local.Files, len(merged)-ncat, local.OwnFiles, local.VersionFiles, offers, extra, time.Since(t2).Round(time.Millisecond)))
	skippedFiles := append(append([]scan.Skipped{}, skipped...), local.Skipped...)
	skippedDirs := append(append([]scan.Skipped{}, goneDirs...), local.SkippedDirs...)
	// Named here as well as in the file list, which a card full of
	// unreadable MRAs can push them past the end of.
	diag.lines = append(diag.lines, goneLines(skippedFiles, skippedDirs)...)
	for _, e := range []error{err, local.Err} {
		if e != nil {
			diag.lines = append(diag.lines, "scan problem: "+e.Error())
		}
	}
	for _, d := range skippedDirs {
		diag.files = append(diag.files, report.File{Path: d.Path + "/", Reason: "folder not read: " + d.Reason})
	}
	for _, s := range skipped {
		diag.files = append(diag.files, report.File{Path: s.Path, Reason: "not readable: " + s.Reason})
	}
	for _, s := range local.Skipped {
		diag.files = append(diag.files, report.File{Path: s.Path, Reason: s.Reason})
	}
	for _, a := range local.Accounted {
		diag.files = append(diag.files, report.File{Path: a.Path, Reason: a.Reason + " (catalogue row " + a.K + ")"})
	}
	res := scanResult{index: idx, status: st, owners: owners, gen: ds.Gen, catalogue: fresh, alts: resolved, altCores: local.VersionCores, altSets: local.VersionSets, notice: notice, final: true, hidden: hidden, iniFound: iniFound, sourceFiles: downloader.Files, diag: diag,
		access: scan.NewCoreAccess(catalogue, idx), complete: err == nil && local.Err == nil}
	// Saved rows can match this scan's by generation and still differ in a
	// title or a field this build adds: the scan's own rows replace them.
	rowsChanged := pathsChanged || nextGen != gen || req.savedLocals && !data.SameLocalRows(rows[ncat:], merged[ncat:])
	if rowsChanged {
		// The row set changes: statuses must index into the new rows.
		res.status, res.owners = scan.Statuses(h.card, idx, merged)
		rows = merged
	}
	if rowsChanged || fresh != nil {
		res.rows, res.nextGen = rows, nextGen
		// Include locals that the new catalogue covered before its scan.
		dropped := droppedLocal(ds.Rows[ds.NCat:], rows[ncat:])
		res.moves = data.LocalTakeovers(dropped, catalogue)
		// A stand-in whose file is now a version of a game that runs here
		// hands its star and remembered version to that game, which offers
		// the file, rather than to whichever row covers the setname on paper.
		for _, r := range dropped {
			if k := local.VersionOwner[r.MRA]; k != "" {
				if res.moves == nil {
					res.moves = map[string]string{}
				}
				res.moves[r.K] = k
			}
		}
	}
	if res.complete && fresh == h.pendingCatalogue.Load() {
		h.saveLocalRows(hash, merged[ncat:])
		h.saveCard(rows, nextGen, scanFolder, res)
		if fresh != nil && req.hasInventory {
			h.saveCatalogue(fresh)
		}
	}
	h.sendScan(res)
}

// alternatives are row r's versions from the last complete scan of this
// dataset. A version on its own core leaves as soon as that core does: the
// first pass of a rescan updates the index before the lists come back.
func (h *host) alternatives(r *data.Row) []string {
	if h.a == nil || h.altGen != h.a.Data().Gen {
		return nil
	}
	return availableAlternatives(h.alts[r.K], h.altCores, h.index)
}

func availableAlternatives(ps []string, cores map[string]string, idx *scan.Index) []string {
	if idx == nil || len(ps) == 0 || len(cores) == 0 {
		return ps
	}
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		if core, ok := cores[p]; ok && !idx.CollectionLauncher(p) && !idx.HasArcadeCore(core) {
			continue
		}
		out = append(out, p)
	}
	return out
}

func (h *host) versionCore(p string) (string, bool) {
	if h.savedCard != nil && !h.savedCard.statusOnly {
		return h.savedCard.Missing[p], false
	}
	return h.index.VersionCore(p)
}

// droppedLocal returns the local rows this scan no longer lists. A standin
// row leaves this way once the card can run the game from the catalogue
// again, and its star and remembered version should follow it there.
func droppedLocal(before, now []data.Row) []data.Row {
	if len(before) == 0 {
		return nil
	}
	keys := make(map[string]bool, len(now))
	for i := range now {
		keys[now[i].K] = true
	}
	var out []data.Row
	for i := range before {
		if !keys[before[i].K] {
			out = append(out, before[i])
		}
	}
	return out
}

// screenshot saves the logical canvas (F12 on a keyboard).
func (h *host) screenshot() {
	dir := filepath.Join(h.root, "screenshots")
	os.MkdirAll(dir, 0755)
	p := filepath.Join(dir, h.a.Screen().String()+"-"+time.Now().Format("20060102-150405")+".png")
	f, err := os.Create(p)
	if err != nil {
		h.lg.Printf("screenshot: %v", err)
		return
	}
	defer f.Close()
	if err := png.Encode(f, h.a.Logical()); err != nil {
		h.lg.Printf("screenshot: %v", err)
		return
	}
	h.lg.Printf("screenshot: %s", p)
	h.a.Notice("saved "+filepath.Base(p), 3*time.Second)
}

// picsFor lists every picture the rows reference, newest updates first,
// with the list thumbnail slot ahead of the others.
func picsFor(ds *data.Dataset) []images.Pic {
	var out []images.Pic
	for _, i := range ds.Order(data.SortUpdated) {
		r := &ds.Rows[i]
		if r.HasMedia("flyer") {
			out = append(out, images.Pic{Key: r.MediaKey, Slot: "flyer"})
		}
		// Videos are larger and downloaded only for the selected game.
		if r.Img != "" && len(r.ImgSlots) > 0 {
			for _, want := range []string{"snap", "title", "ingame"} {
				for _, s := range r.ImgSlots {
					if data.ShotKind(s) == want {
						out = append(out, images.Pic{Key: r.Img, Slot: s})
					}
				}
			}
		} else if r.Core != "" && !r.IsArcade() {
			out = append(out, images.Pic{Key: r.Core, Slot: "system"})
		}
	}
	return out
}

// rotateLog keeps an append-only log under logMax: once it is larger, it
// becomes the ".1" file (log.txt -> log.1.txt) and a fresh one starts.
func rotateLog(path string) {
	if st, err := os.Stat(path); err == nil && st.Size() > logMax {
		ext := filepath.Ext(path)
		os.Rename(path, strings.TrimSuffix(path, ext)+".1"+ext)
	}
}

func openLog(path string) *log.Logger {
	rotateLog(path)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return log.New(os.Stderr, "", log.Ltime|log.Lmicroseconds)
	}
	return log.New(f, "", log.Ltime|log.Lmicroseconds)
}

// frameStats keeps the last frames' paint, vsync wait and copy times, and
// when each landed, for the cadence between presents.
type frameStats struct {
	n               int
	paint, wait, cp [256]time.Duration
	last            time.Time   // when the last frame's copy began: the vertical blank it landed on
	buckets         map[int]int // intervals between copies, to the millisecond, since the start
}

// add records a frame; at is when its copy began (after the vsync wait).
func (f *frameStats) add(p, w, c time.Duration, at time.Time) {
	i := f.n % len(f.paint)
	f.paint[i], f.wait[i], f.cp[i] = p, w, c
	f.n++
	if !f.last.IsZero() {
		if f.buckets == nil {
			f.buckets = map[int]int{}
		}
		f.buckets[min(int(at.Sub(f.last).Round(time.Millisecond)/time.Millisecond), 999)]++
	}
	f.last = at
}

// Cadence tallies the intervals between copies since the start to the
// millisecond, longest first: a steady 30 fps on a 60 Hz picture reads as
// one 33 ms bucket, a frame that missed its vertical blank as a 50 ms one.
func (f *frameStats) Cadence() string {
	buckets := f.buckets
	if len(buckets) == 0 {
		return "none"
	}
	keys := make([]int, 0, len(buckets))
	for ms := range buckets {
		keys = append(keys, ms)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(keys)))
	parts := make([]string, 0, len(keys))
	for _, ms := range keys {
		parts = append(parts, fmt.Sprintf("%dms x%d", ms, buckets[ms]))
	}
	return strings.Join(parts, ", ")
}

func (f *frameStats) String() string {
	n := min(f.n, len(f.paint))
	if n == 0 {
		return "none"
	}
	stat := func(a *[256]time.Duration) string {
		var sum, mx time.Duration
		for i := 0; i < n; i++ {
			sum += a[i]
			if a[i] > mx {
				mx = a[i]
			}
		}
		return fmt.Sprintf("avg %s max %s", (sum / time.Duration(n)).Round(100*time.Microsecond), mx.Round(100*time.Microsecond))
	}
	return fmt.Sprintf("%d frames; paint %s; vsync wait %s; copy %s", f.n, stat(&f.paint), stat(&f.wait), stat(&f.cp))
}
