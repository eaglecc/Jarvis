//go:build windows

package windows

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	qunsBusy                 = 2
	qunsRunningD3DFullScreen = 3
	qunsPresentationMode     = 4
	fullscreenPollInterval   = 900 * time.Millisecond
)

var (
	shell32                          = windows.NewLazySystemDLL("shell32.dll")
	procSHQueryUserNotificationState = shell32.NewProc("SHQueryUserNotificationState")
)

func startFullscreenWatcher(onChange func(hidden bool)) {
	go func() {
		lastHidden := false
		for {
			state, err := queryUserNotificationState()
			hidden := err == nil && shouldHideForNotificationState(state)
			if hidden != lastHidden {
				lastHidden = hidden
				onChange(hidden)
			}
			time.Sleep(fullscreenPollInterval)
		}
	}()
}

func queryUserNotificationState() (uint32, error) {
	var state uint32
	result, _, callErr := procSHQueryUserNotificationState.Call(
		uintptr(unsafe.Pointer(&state)),
	)
	if int32(result) < 0 {
		return 0, callErr
	}
	return state, nil
}

func shouldHideForNotificationState(state uint32) bool {
	return state == qunsBusy ||
		state == qunsRunningD3DFullScreen ||
		state == qunsPresentationMode
}
