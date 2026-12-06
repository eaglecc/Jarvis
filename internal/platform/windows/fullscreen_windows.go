//go:build windows

package windows

import (
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	qunsNotPresent           = 1
	qunsBusy                 = 2
	qunsRunningD3DFullScreen = 3
	qunsPresentationMode     = 4
	fullscreenPollInterval   = 900 * time.Millisecond
	monitorDefaultToNearest  = 2
)

var (
	shell32                          = windows.NewLazySystemDLL("shell32.dll")
	procSHQueryUserNotificationState = shell32.NewProc("SHQueryUserNotificationState")
	procMonitorFromWindow            = hitTestUser32.NewProc("MonitorFromWindow")
	procGetMonitorInfo               = hitTestUser32.NewProc("GetMonitorInfoW")
)

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

func startFullscreenWatcher(onChange func(hidden bool)) {
	go func() {
		lastHidden := false
		for {
			state, err := queryUserNotificationState()
			fullscreenWindow := false
			if err == nil && state == qunsBusy {
				fullscreenWindow = foregroundWindowIsFullscreen()
			}
			hidden := err == nil && shouldHideForNotificationState(state, fullscreenWindow)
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

func shouldHideForNotificationState(state uint32, foregroundFullscreen bool) bool {
	switch state {
	case qunsRunningD3DFullScreen, qunsPresentationMode:
		return true
	case qunsBusy:
		return foregroundFullscreen
	default:
		return false
	}
}

func foregroundWindowIsFullscreen() bool {
	hwnd := windows.GetForegroundWindow()
	if hwnd == 0 || uintptr(hwnd) == petWindowHandle {
		return false
	}
	if isDesktopShellWindow(hwnd) {
		return false
	}

	var bounds rect
	ok, _, _ := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&bounds)))
	if ok == 0 {
		return false
	}

	monitor, _, _ := procMonitorFromWindow.Call(uintptr(hwnd), monitorDefaultToNearest)
	if monitor == 0 {
		return false
	}
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ = procGetMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return false
	}

	return coversMonitor(bounds, info.Monitor)
}

func isDesktopShellWindow(hwnd windows.HWND) bool {
	className := make([]uint16, 256)
	length, _ := windows.GetClassName(hwnd, &className[0], int32(len(className)))
	if length == 0 {
		return false
	}
	switch strings.ToLower(windows.UTF16ToString(className[:length])) {
	case "progman", "workerw", "shell_traywnd":
		return true
	default:
		return false
	}
}

func coversMonitor(windowBounds, monitorBounds rect) bool {
	const tolerance int32 = 2
	return windowBounds.Left <= monitorBounds.Left+tolerance &&
		windowBounds.Top <= monitorBounds.Top+tolerance &&
		windowBounds.Right >= monitorBounds.Right-tolerance &&
		windowBounds.Bottom >= monitorBounds.Bottom-tolerance
}
