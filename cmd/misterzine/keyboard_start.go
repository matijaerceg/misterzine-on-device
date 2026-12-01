//go:build linux

package main

import (
	"errors"
	"os"
	"syscall"
	"time"

	"github.com/matijaerceg/misterzine-on-device/internal/platform/mister"
)

func menuSelectionCurrent(selected time.Time) bool {
	st, err := os.Stat(corenameFile)
	return err == nil && st.ModTime().Equal(selected) && coreName() == "misterzine"
}

// An entry can now be selected before udev has finished bringing up /dev/uinput.
// Keep the original request alive briefly as long as it still owns the menu.
func waitForMenuKeyboard(open func(string) (*mister.VKeyboard, error), current func() bool, pause func(time.Duration)) (*mister.VKeyboard, error) {
	for attempt := 0; ; attempt++ {
		if !current() {
			return nil, errHandoffCanceled
		}
		kbd, err := open("misterzine launcher")
		if err == nil || attempt == 20 {
			return kbd, err
		}
		if !errors.Is(err, os.ErrNotExist) && !errors.Is(err, syscall.ENODEV) && !errors.Is(err, syscall.ENXIO) && !errors.Is(err, syscall.EAGAIN) && !errors.Is(err, syscall.EBUSY) {
			return nil, err
		}
		pause(250 * time.Millisecond)
	}
}
