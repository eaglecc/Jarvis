//go:build windows

package windows

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

const (
	gwlpWndProc   = -4
	wmNcHitTest   = 0x0084
	htTransparent = ^uintptr(0)
)

type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

var (
	hitTestUser32        = windows.NewLazySystemDLL("user32.dll")
	procSetWindowLongPtr = hitTestUser32.NewProc("SetWindowLongPtrW")
	procCallWindowProc   = hitTestUser32.NewProc("CallWindowProcW")
	procGetWindowRect    = hitTestUser32.NewProc("GetWindowRect")
	originalPetWndProc   uintptr
	petWindowHandle      uintptr
	petWndProcCallback   = syscall.NewCallback(petWindowProc)
)

func installPetHitTest(window *application.WebviewWindow) error {
	nativeWindow := window.NativeWindow()
	if nativeWindow == nil {
		return fmt.Errorf("native window is not ready")
	}
	hwnd := uintptr(nativeWindow)
	petWindowHandle = hwnd
	procIndex := int32(gwlpWndProc)

	original, _, callErr := procSetWindowLongPtr.Call(
		hwnd,
		uintptr(procIndex),
		petWndProcCallback,
	)
	if original == 0 {
		return fmt.Errorf("SetWindowLongPtrW: %w", callErr)
	}
	originalPetWndProc = original
	return nil
}

func petWindowProc(hwnd, message, wParam, lParam uintptr) uintptr {
	if uint32(message) == wmNcHitTest && hwnd == petWindowHandle {
		screenX := int32(int16(lParam & 0xffff))
		screenY := int32(int16((lParam >> 16) & 0xffff))

		var bounds rect
		ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
		if ok != 0 {
			insidePet := pointIsInsidePet(
				int(screenX-bounds.Left),
				int(screenY-bounds.Top),
				int(bounds.Right-bounds.Left),
				int(bounds.Bottom-bounds.Top),
			)
			if !insidePet {
				return htTransparent
			}
		}
	}

	if originalPetWndProc == 0 {
		return 0
	}
	result, _, _ := procCallWindowProc.Call(
		originalPetWndProc,
		hwnd,
		message,
		wParam,
		lParam,
	)
	return result
}

func pointIsInsidePet(x, y, width, height int) bool {
	if width <= 0 || height <= 0 {
		return false
	}

	hintWidth := width - 50
	hintLeft := (width - hintWidth) / 2
	if x >= hintLeft && x <= hintLeft+hintWidth && y >= 0 && y <= 48 {
		return true
	}

	bodyLeft := 34
	bodyRight := width - bodyLeft
	bodyTop := 56
	bodyBottom := height - 12
	return x >= bodyLeft && x <= bodyRight && y >= bodyTop && y <= bodyBottom
}
