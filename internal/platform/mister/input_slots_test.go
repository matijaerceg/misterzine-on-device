//go:build linux

package mister

import (
	"encoding/binary"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/matijaerceg/misterzine-on-device/internal/platform"
)

// writeSlotMap writes a v3 map with the given define-slot codes (Right Left
// Down Up A B X Y L R Select Start), the OK/back pair Main uses for its
// own menu, and optionally the menu stick's axis numbers.
func writeSlotMap(t *testing.T, dir string, slots [12]uint32, ok, back uint32, menuX, menuY uint32) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 128)
	for i, code := range slots {
		binary.LittleEndian.PutUint32(b[i*4:], code)
	}
	binary.LittleEndian.PutUint32(b[23*4:], back<<16|ok) // SYS_BTN_MENU_FUNC
	binary.LittleEndian.PutUint32(b[28*4:], menuX)       // SYS_AXIS_X
	binary.LittleEndian.PutUint32(b[29*4:], menuY)       // SYS_AXIS_Y
	if err := os.WriteFile(filepath.Join(dir, "input_045e_028e_v3.map"), b, 0644); err != nil {
		t.Fatal(err)
	}
}

func axisBits(axes ...uint16) (abs [8]byte) {
	for _, a := range axes {
		abs[a/8] |= 1 << (a % 8)
	}
	return
}

// The user's 8BitDo in Xbox mode, defined by position (A right, B bottom)
// with MENU OK on the bottom button and MENU BACK on the right one, the
// d-pad on the hat (axes 16/17) and R on the left trigger (axis 2): Main
// sends Enter for the bottom button, but the app must treat the button
// defined as A as A regardless of the OK/back choice, and read the hat and
// trigger edges itself.
func TestPadSlotsFollowTheDefine(t *testing.T) {
	dir := t.TempDir()
	writeSlotMap(t, filepath.Join(dir, "inputs"), [12]uint32{801, 800, 803, 802, 305, 304, 308, 307, 310, 773, 314, 315}, 304, 305, 0x20000, 0x20001)
	bits := buttonBits(304, 305, 307, 308, 310, 314, 315)
	abs := axisBits(0, 1, 2, 5, 16, 17)
	m := loadPadMapping(dir, "045e_028e", bits, abs)
	if !m.Mapped || m.Code != 315 || m.Note != "" {
		t.Fatalf("mapping: %+v", m)
	}
	want := map[uint16]platform.Key{
		305: platform.KeyEnter, 304: platform.KeyBack, 308: platform.KeyTab, 307: platform.KeySpace,
		310: platform.KeyPageUp, 773: platform.KeyPageDown, 314: platform.KeySelect, 315: platform.KeyStart,
		801: platform.KeyRight, 800: platform.KeyLeft, 803: platform.KeyDown, 802: platform.KeyUp,
		AxisCode(0, true): platform.KeyRight, AxisCode(0, false): platform.KeyLeft, AxisCode(1, true): platform.KeyDown, AxisCode(1, false): platform.KeyUp,
	}
	if len(m.Keys) != len(want) {
		t.Fatalf("keys %v", m.Keys)
	}
	for code, key := range want {
		if m.Keys[code] != key {
			t.Fatalf("code %d = %v, want %v", code, m.Keys[code], key)
		}
	}
	if m.Slots["R"] != 773 || m.Slots["Select"] != 314 || m.Slots["Up"] != 802 || !m.bothEdges(0) || m.bothEdges(2) {
		t.Fatalf("slots %v menu %v", m.Slots, m.menu)
	}
	p := m.info("event3", "pad", 0x045e, 0x028e)
	if p.Slot(305) != "A" || p.Slot(304) != "B" || p.Slot(773) != "R" || p.Slot(802) != "Up" || p.Slot(999) != "" || p.MenuStick != "axes 0/1" {
		t.Fatalf("pad info %+v", p)
	}
	// MENU OK on the bottom button (slot B) and MENU BACK on the right one
	// (slot A) are reported by slot name for the app to follow
	if p.OK != "B" || p.Back != "A" {
		t.Fatalf("OK %q back %q, want B and A", p.OK, p.Back)
	}
	// OK on a button in no slot is named by its code; unset, or one button
	// for both, is no choice at all
	writeSlotMap(t, filepath.Join(dir, "inputs"), [12]uint32{801, 800, 803, 802, 305, 304, 308, 307, 310, 773, 314, 315}, 316, 304, 0, 0)
	if p := loadPadMapping(dir, "045e_028e", bits, abs).info("event3", "pad", 0, 0); p.OK != "btn 316" || p.Back != "B" {
		t.Fatalf("OK off-slot: OK %q back %q", p.OK, p.Back)
	}
	writeSlotMap(t, filepath.Join(dir, "inputs"), [12]uint32{801, 800, 803, 802, 305, 304, 308, 307, 310, 773, 314, 315}, 304, 304, 0, 0)
	if p := loadPadMapping(dir, "045e_028e", bits, abs).info("event3", "pad", 0, 0); p.OK != "" || p.Back != "" {
		t.Fatalf("OK = back: OK %q back %q", p.OK, p.Back)
	}
	d := &device{pad: true, mapping: m, name: "pad", abs: map[uint16]absInfo{}, axisEdge: map[uint16]uint8{}}
	if k, ok := d.inputKey(314); !ok || k != platform.KeySelect {
		t.Fatal("Select should arrive as the quick-toggle modifier:", k, ok)
	}
	// a slot whose code this node cannot report is left to Main
	writeSlotMap(t, filepath.Join(dir, "inputs"), [12]uint32{801, 800, 803, 802, 305, 304, 308, 307, 310, 773, 314, 315}, 0, 0, 0, 0)
	if m := loadPadMapping(dir, "045e_028e", bits, axisBits(16, 17)); m.Keys[773] != platform.KeyNone || len(m.Keys) != 11 {
		t.Fatalf("trigger without the axis: %v", m.Keys)
	}
	// keyboard-coded slots (an encoder) are not raw pad buttons
	writeSlotMap(t, filepath.Join(dir, "inputs"), [12]uint32{106, 105, 108, 103, 28, 1, 15, 57, 0, 0, 0, 315}, 0, 0, 0, 0)
	if m := loadPadMapping(dir, "045e_028e", bits, abs); len(m.Keys) != 1 || m.Keys[315] != platform.KeyStart {
		t.Fatalf("keyboard-coded map: %+v", m)
	}
}

func absEvent(typ, code uint16, val int32) []byte {
	b := make([]byte, 16)
	binary.LittleEndian.PutUint16(b[8:], typ)
	binary.LittleEndian.PutUint16(b[10:], code)
	binary.LittleEndian.PutUint32(b[12:], uint32(val))
	return b
}

// Axis edges: the hat presses at either end, the trigger only towards its
// maximum, the stick both ways past a quarter of its range, with releases
// when they return; a fixture supplies the ranges the kernel would.
func TestAxisEdgesBecomeSlotPresses(t *testing.T) {
	dir := t.TempDir()
	writeSlotMap(t, filepath.Join(dir, "inputs"), [12]uint32{801, 800, 803, 802, 305, 304, 308, 307, 310, 773, 314, 315}, 0, 0, 0x20000, 0x20001)
	m := loadPadMapping(dir, "045e_028e", buttonBits(304, 305, 307, 308, 310, 314, 315), axisBits(0, 1, 2, 5, 16, 17))
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	in := &Input{ch: make(chan platform.Event, 64), log: log.New(io.Discard, "", 0), stop: make(chan struct{}), devs: map[string]*device{}}
	d := &device{f: r, pad: true, mapping: m, name: "pad", held: map[uint16]platform.Key{},
		abs:      map[uint16]absInfo{16: {-1, 1, true}, 17: {-1, 1, true}, 2: {0, 255, true}, 5: {0, 255, true}, 0: {-32768, 32767, true}, 1: {-32768, 32767, true}},
		axisEdge: map[uint16]uint8{}}
	in.wg.Add(1)
	go in.read(d)
	for _, e := range [][3]int32{
		{evAbs, 16, 1}, {evAbs, 16, 0}, // hat right, release
		{evAbs, 17, -1}, {evAbs, 17, 1}, {evAbs, 17, 0}, // hat up, straight to down, release
		{evAbs, 2, 40}, {evAbs, 2, 250}, {evAbs, 2, 100}, {evAbs, 2, 0}, // trigger: below threshold, pressed, released once back inside
		{evAbs, 5, 255}, {evAbs, 5, 0}, // unmapped trigger: reported for the tester only
		{evAbs, 0, -30000}, {evAbs, 0, 0}, {evAbs, 0, 30000}, {evAbs, 0, 0}, // stick left, centre, right, centre
		{evKey, 305, 1}, {evKey, 305, 0},
	} {
		if _, err := w.Write(absEvent(uint16(e[0]), uint16(e[1]), e[2])); err != nil {
			t.Fatal(err)
		}
	}
	w.Close()
	in.wg.Wait()
	type got struct {
		key     platform.Key
		code    uint16
		pressed bool
	}
	var events []got
	for len(in.ch) > 0 {
		e := <-in.ch
		events = append(events, got{e.Key, e.Code, e.Pressed})
	}
	want := []got{
		{platform.KeyRight, 801, true}, {platform.KeyRight, 801, false},
		{platform.KeyUp, 802, true}, {platform.KeyUp, 802, false}, {platform.KeyDown, 803, true}, {platform.KeyDown, 803, false},
		{platform.KeyPageDown, 773, true}, {platform.KeyPageDown, 773, false},
		{platform.KeyOther, AxisCode(5, true), true}, {platform.KeyOther, AxisCode(5, true), false},
		{platform.KeyLeft, AxisCode(0, false), true}, {platform.KeyLeft, AxisCode(0, false), false}, {platform.KeyRight, AxisCode(0, true), true}, {platform.KeyRight, AxisCode(0, true), false},
		{platform.KeyEnter, 305, true}, {platform.KeyEnter, 305, false},
	}
	if len(events) != len(want) {
		t.Fatalf("got %d events %v, want %d", len(events), events, len(want))
	}
	for i := range want {
		if events[i] != want[i] {
			t.Fatalf("event %d = %v, want %v", i, events[i], want[i])
		}
	}
}

// While a mapped pad is being read, everything Main types for pads through
// its virtual keyboard is dropped; with no mapped pad it is all used.
func TestVirtualKeysDroppedWhileMappedPadPresent(t *testing.T) {
	for _, raw := range []bool{true, false} {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		in := &Input{ch: make(chan platform.Event, 16), log: log.New(io.Discard, "", 0), stop: make(chan struct{}), devs: map[string]*device{}}
		in.rawFace.Store(raw)
		d := &device{f: r, name: "MiSTer virtual input", held: map[uint16]platform.Key{}}
		in.wg.Add(1)
		go in.read(d)
		for _, pair := range [][2]uint16{{keyEnter, 1}, {keyEnter, 0}, {keyDown, 1}, {keyDown, 0}, {keyEsc, 1}, {keyEsc, 0}, {keyTab, 1}, {keySpace, 1}} {
			if _, err := w.Write(absEvent(evKey, pair[0], int32(pair[1]))); err != nil {
				t.Fatal(err)
			}
		}
		w.Close()
		in.wg.Wait()
		n := len(in.ch)
		if raw && n != 0 {
			t.Fatalf("raw mode: %d events passed", n)
		}
		if !raw && n != 10 { // 8 events + the disconnect releases of the held Tab and Space
			t.Fatalf("translated mode: got %d events", n)
		}
	}
}

// Suppress Main only when every connected pad is held exclusively.
func TestRawFaceFollowsMappedPads(t *testing.T) {
	in := &Input{log: log.New(io.Discard, "", 0), devs: map[string]*device{}}
	in.updateRawFace()
	if in.rawFace.Load() {
		t.Fatal("no devices")
	}
	in.devs["event0"] = &device{pad: true, mapping: padMapping{Code: 315}}
	in.updateRawFace()
	if in.rawFace.Load() {
		t.Fatal("a Start-only pad must keep Main's translation")
	}
	in.devs["event1"] = &device{pad: true, grabbed: true, mapping: padMapping{Mapped: true, direct: true}}
	in.updateRawFace()
	if in.rawFace.Load() {
		t.Fatal("a fallback pad still needs Main with a directly held pad present")
	}
	delete(in.devs, "event0")
	in.updateRawFace()
	if !in.rawFace.Load() {
		t.Fatal("mapped pad should switch to raw reading")
	}
	delete(in.devs, "event1")
	in.updateRawFace()
	if in.rawFace.Load() {
		t.Fatal("unplugging the mapped pad should restore the translation")
	}
}

func TestUnmappedRightStickReportsBothDirections(t *testing.T) {
	d := &device{mapping: padMapping{}, abs: map[uint16]absInfo{3: {-32768, 32767, true}, 4: {-32768, 32767, true}, 2: {0, 255, true}}, axisEdge: map[uint16]uint8{}}
	for _, axis := range []uint16{3, 4} {
		down := d.axisEvents(axis, -32768)
		if len(down) != 1 || down[0].code != AxisCode(axis, false) || !down[0].pressed {
			t.Fatal("negative direction missing", axis, down)
		}
		cross := d.axisEvents(axis, 32767)
		if len(cross) != 2 || cross[0].pressed || !cross[1].pressed || cross[1].code != AxisCode(axis, true) {
			t.Fatal("axis crossing", cross)
		}
		up := d.axisEvents(axis, 0)
		if len(up) != 1 || up[0].pressed {
			t.Fatal("no release", up)
		}
	}
	if events := d.axisEvents(2, 0); len(events) != 0 {
		t.Fatal("trigger at rest became a negative press", events)
	}
}

func TestMixedPadsKeepMainTranslationWhenDirectPadIsGrabbed(t *testing.T) {
	in := &Input{ch: make(chan platform.Event, 8), stop: make(chan struct{}), log: log.New(io.Discard, "", 0), devs: map[string]*device{}}
	adapter := &device{pad: true, physical: true, grabbed: true, mapping: padMapping{direct: true}}
	in.devs["adapter"] = adapter
	in.devs["fallback"] = &device{pad: true, physical: true}
	virtual := &device{name: "MiSTer virtual input", held: map[uint16]platform.Key{}}
	in.updateRawFace()
	in.emit(virtual, keyDown, true, 0, time.Now())
	if len(in.ch) != 1 || (<-in.ch).Key != platform.KeyDown {
		t.Fatal("fallback pad lost navigation")
	}
	delete(in.devs, "fallback")
	in.updateRawFace()
	in.emit(virtual, keyDown, false, 0, time.Now())
	if len(in.ch) != 1 {
		t.Fatal("losing the fallback route left the direction held")
	}
	if ev := <-in.ch; ev.Key != platform.KeyDown || ev.Pressed {
		t.Fatalf("unexpected release: %+v", ev)
	}
	in.emit(virtual, keyDown, true, 0, time.Now())
	in.devs["fallback"] = &device{pad: true}
	in.updateRawFace()
	in.emit(virtual, keyDown, false, 0, time.Now())
	if len(in.ch) != 0 {
		t.Fatal("a suppressed press produced a stray action")
	}
}

// Replay a Bluetooth pad beside an exclusively held adapter and a software
// gamepad. Feed evdev records through the reader, including Main's keyboard
// translation when the controller is shared.
func TestBluetoothPadWithAdapterReplay(t *testing.T) {
	for _, tc := range []struct {
		name                                string
		saved, identified, standard, direct bool
		wantFace                            platform.Key
	}{
		{"v4 saved buttons", true, true, true, true, platform.KeyEnter},
		{"standard Bluetooth without a map", false, true, true, true, platform.KeyBack},
		{"unidentified pad through Main", false, false, true, false, platform.KeyEnter},
		{"nonstandard Bluetooth through Main", false, true, false, false, platform.KeyEnter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.saved {
				writeV4Pad(t, dir, 176)
			}
			id := inputIdentity{id: [4]uint16{busBluetooth, 0x054c, 0x0ce6}}
			if tc.identified {
				id.uniq = "paired-controller"
			}
			bits := buttonBits(btnSouth, btnStart, btnMode)
			if tc.standard {
				bits = buttonBits(btnSouth, btnEast, btnStart, btnMode)
			}
			m := id.padMapping(dir, bits, axisBits(16, 17))
			if m.direct != tc.direct {
				t.Fatalf("unexpected route: %+v", m)
			}
			pad := &device{path: "event5", pad: true, mapping: m, grabbed: m.direct, physical: id.physical(), name: "Bluetooth pad", held: map[uint16]platform.Key{}, axisEdge: map[uint16]uint8{}, abs: map[uint16]absInfo{17: {-1, 1, true}}}
			relayID := inputIdentity{id: [4]uint16{3, 0x054c, 0x0ce6}}
			relay := &device{pad: true, mapping: relayID.padMapping(dir, bits, axisBits(16, 17))}
			if relay.mapping.direct {
				t.Fatal("software pad with matching IDs would be grabbed")
			}
			in := &Input{ch: make(chan platform.Event, 32), stop: make(chan struct{}), log: log.New(io.Discard, "", 0),
				devs: map[string]*device{"event0": {pad: true, grabbed: true, mapping: padMapping{direct: true}}, "event4": relay, pad.path: pad}}
			in.updateRawFace()
			replay := func(d *device, records [][3]int32) {
				t.Helper()
				r, w, err := os.Pipe()
				if err != nil {
					t.Fatal(err)
				}
				d.f = r
				in.wg.Add(1)
				go in.read(d)
				for _, rec := range records {
					if _, err := w.Write(absEvent(uint16(rec[0]), uint16(rec[1]), rec[2])); err != nil {
						t.Fatal(err)
					}
				}
				w.Close()
				in.wg.Wait()
			}
			replay(pad, [][3]int32{{evKey, btnSouth, 1}, {evKey, btnSouth, 0}, {evAbs, 17, 1}, {evAbs, 17, 0}})
			if !m.direct {
				main := &device{name: "MiSTer virtual input", held: map[uint16]platform.Key{}}
				replay(main, [][3]int32{{evKey, keyEnter, 1}, {evKey, keyEnter, 0}, {evKey, keyDown, 1}, {evKey, keyDown, 0}})
			}
			var actions []platform.Event
			for len(in.ch) > 0 {
				if ev := <-in.ch; !ev.ObservationOnly {
					actions = append(actions, ev)
				}
			}
			want := []platform.Key{tc.wantFace, tc.wantFace, platform.KeyDown, platform.KeyDown}
			if len(actions) != len(want) {
				t.Fatalf("actions: %+v", actions)
			}
			for i, key := range want {
				if actions[i].Key != key || actions[i].Pressed != (i%2 == 0) {
					t.Fatalf("action %d: %+v", i, actions[i])
				}
			}
		})
	}
}
