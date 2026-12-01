//go:build linux

package main

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/matijaerceg/misterzine-on-device/internal/platform/mister"
)

func TestMenuKeyboardAtBoot(t *testing.T) {
	for _, tc := range []struct {
		name    string
		first   error
		readyAt int
		cancel  bool
		want    error
		calls   int
	}{
		{"already present", nil, 1, false, nil, 1},
		{"device appears", os.ErrNotExist, 3, false, nil, 3},
		{"selection changes while waiting", os.ErrNotExist, 3, true, errHandoffCanceled, 1},
		{"permission error", os.ErrPermission, 0, false, os.ErrPermission, 1},
		{"still absent", os.ErrNotExist, 0, false, os.ErrNotExist, 21},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attempts := 0
			selected := true
			kbd, err := waitForMenuKeyboard(func(string) (*mister.VKeyboard, error) {
				attempts++
				if attempts == tc.readyAt {
					return &mister.VKeyboard{}, nil
				}
				return nil, tc.first
			}, func() bool { return selected }, func(time.Duration) { selected = !tc.cancel })
			if attempts != tc.calls || !errors.Is(err, tc.want) || (kbd != nil) != (tc.want == nil) {
				t.Fatalf("attempts=%d keyboard=%v err=%v", attempts, kbd != nil, err)
			}
		})
	}
}
