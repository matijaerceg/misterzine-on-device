package app

import (
	"time"

	"github.com/matijaerceg/misterzine-on-device/internal/platform"
)

func (a *App) controlKeyboardAvailable(separate bool) bool {
	for _, p := range a.controlInput.devices {
		if p.Keyboard && (!separate || p.Node != a.mapping.device.Node || controlID(p) != controlID(a.mapping.device)) {
			return true
		}
	}
	return false
}

type invitationPress struct {
	event               platform.Event
	since, missingSince time.Time
}

// Use the second oldest distinct hold. A third input can come and go
// without resetting a pair. A replacement button earns its own full second.
func (a *App) refreshInvitationHold() int {
	d := &a.mapping.check
	groups := make(map[string]time.Time, len(d.introHeld))
	for _, press := range d.introHeld {
		if !press.missingSince.IsZero() {
			continue
		}
		key := a.controlGestureToken(press.event)
		if start, ok := groups[key]; !ok || press.since.Before(start) {
			groups[key] = press.since
		}
	}
	var first, second time.Time
	for _, start := range groups {
		if first.IsZero() || start.Before(first) {
			first, second = start, first
		} else if second.IsZero() || start.Before(second) {
			second = start
		}
	}
	if !second.IsZero() {
		d.introChord = true
	}
	d.introAt = first
	if d.introChord {
		d.introAt = second
	}
	return len(groups)
}

func (a *App) deferControlInvitation() {
	if !a.mapping.device.Keyboard {
		if a.controlInput.deferredPads == nil {
			a.controlInput.deferredPads = map[string]bool{}
		}
		a.controlInput.deferredPads[controlID(a.mapping.device)] = true
	}
	a.exitControlCheck()
}

// Invitation holds retain source identity, so two devices with the same button
// code cannot accidentally release each other's input. Only the target can begin;
// two buttons on any readable devices can dismiss.
func (a *App) handleControlInvitation(raw platform.Event, fresh bool) bool {
	v, d := &a.mapping, &a.mapping.check
	a.all = true
	token := controlToken(raw)
	if raw.Cancelled {
		if _, held := d.introHeld[token]; !held {
			return true
		}
		delete(d.introHeld, token)
		d.introCancelled = true
		a.refreshInvitationHold()
		return true
	}
	if !raw.At.IsZero() && raw.At.Before(d.opened) {
		return true
	}
	known := false
	for _, p := range a.controlInput.devices {
		if controlID(p) == raw.DeviceID && p.Node == raw.Node {
			known = true
			break
		}
	}
	if !known || raw.Code == 0 {
		return true
	}
	own := raw.DeviceID == controlID(v.device) && raw.Node == v.device.Node
	if fresh && raw.Keyboard && raw.Code == 1 {
		a.deferControlInvitation()
		return true
	}
	if raw.Pressed {
		if !fresh {
			return true
		}
		if len(d.introHeld) == 0 {
			d.introChord = false
			d.introCancelled = false
			d.introBlocked = len(d.ignored) > 0 || len(d.entryHeld) > 0
		}
		d.introHeld[token] = invitationPress{event: raw, since: a.controlNow()}
		count := a.refreshInvitationHold()
		if v.mode == "initial-role" && own && !d.introBlocked && count == 1 {
			switch raw.Code {
			case 103:
				v.cursor = 0
			case 108:
				v.cursor = 1
			}
		}
	} else {
		press, held := d.introHeld[token]
		delete(d.introHeld, token)
		if !held {
			return true
		}
		a.refreshInvitationHold()
		if len(d.introHeld) > 0 {
			return true
		}
		if v.mode == "initial-role" && own && !d.introBlocked && !d.introChord && !d.introCancelled {
			if press.event.Code == 28 {
				a.actControlPopup(platform.KeyEnter)
			} else if press.event.Code != 103 && press.event.Code != 108 {
				v.cursor = 1 - v.cursor
			}
		}
		d.introAt = time.Time{}
	}
	a.all = true
	return true
}

func (a *App) tickControlInvitation(now time.Time) {
	d := &a.mapping.check
	if len(d.introHeld) == 0 {
		return
	}
	for token, press := range d.introHeld {
		ev := press.event
		found := false
		for _, p := range a.controlInput.devices {
			if controlID(p) != ev.DeviceID || p.Node != ev.Node {
				continue
			}
			found = !p.HeldKnown || ev.Code >= 0x300
			for _, code := range p.Held {
				found = found || code == ev.Code
			}
		}
		if found {
			if !press.missingSince.IsZero() {
				press.missingSince = time.Time{}
				d.introHeld[token] = press
			}
			continue
		}
		if press.missingSince.IsZero() {
			press.missingSince = now
			d.introHeld[token] = press
		} else if now.Sub(press.missingSince) >= 150*time.Millisecond {
			d.introCancelled = true
			delete(d.introHeld, token)
			delete(a.controlInput.held, token)
			delete(a.controlInput.keys, token)
		}
	}
	count := a.refreshInvitationHold()
	if d.introAt.IsZero() || (d.introCancelled && !d.introChord) {
		return
	}
	if now.Sub(d.introAt) < controlHoldDuration {
		return
	}
	if d.introChord {
		a.deferControlInvitation()
		return
	}
	if count != 1 || d.introBlocked {
		return
	}
	for _, press := range d.introHeld {
		ev := press.event
		if ev.DeviceID != controlID(a.mapping.device) || ev.Node != a.mapping.device.Node {
			return
		}
	}
	if a.mapping.mode == "initial-role" {
		a.actControlPopup(platform.KeyEnter)
		if a.screen == ScreenControls && a.mapping.mode == "initial-role" {
			d.introCancelled = true
			d.introAt = time.Time{}
		}
	} else {
		a.startBasicSetup()
	}
}

func (a *App) controlInvitationProgress() (time.Time, time.Time) {
	d := &a.mapping.check
	if d.introChord {
		return time.Time{}, d.introAt
	}
	if d.introBlocked || d.introCancelled {
		return time.Time{}, time.Time{}
	}
	for _, press := range d.introHeld {
		ev := press.event
		if ev.DeviceID == controlID(a.mapping.device) && ev.Node == a.mapping.device.Node {
			return d.introAt, time.Time{}
		}
	}
	return time.Time{}, time.Time{}
}
