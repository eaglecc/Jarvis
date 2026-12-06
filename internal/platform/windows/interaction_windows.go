//go:build windows

package windows

import (
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

const (
	gwlpWndProc   = -4
	wmNcHitTest   = 0x0084
	htTransparent = ^uintptr(0)
	swpNoSize     = 0x0001
	swpNoZOrder   = 0x0004
	swpNoActivate = 0x0010
	vkLeftButton  = 0x01
)

type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type point struct {
	X int32
	Y int32
}

var (
	hitTestUser32        = windows.NewLazySystemDLL("user32.dll")
	procSetWindowLongPtr = hitTestUser32.NewProc("SetWindowLongPtrW")
	procCallWindowProc   = hitTestUser32.NewProc("CallWindowProcW")
	procGetWindowRect    = hitTestUser32.NewProc("GetWindowRect")
	procGetCursorPos     = hitTestUser32.NewProc("GetCursorPos")
	procGetAsyncKeyState = hitTestUser32.NewProc("GetAsyncKeyState")
	procSetWindowPos     = hitTestUser32.NewProc("SetWindowPos")
	originalPetWndProc   uintptr
	petWindowHandle      uintptr
	petWndProcCallback   = syscall.NewCallback(petWindowProc)
	petDragActive        atomic.Bool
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

	bodyLeft := 38
	bodyRight := width - 38
	bodyTop := 62
	bodyBottom := height - 32
	return x >= bodyLeft && x <= bodyRight && y >= bodyTop && y <= bodyBottom
}

func beginPetDrag(hwnd uintptr) error {
	if hwnd == 0 {
		return errors.New("pet window handle is unavailable")
	}
	if !petDragActive.CompareAndSwap(false, true) {
		return nil
	}

	var cursor point
	ok, _, callErr := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	if ok == 0 {
		petDragActive.Store(false)
		slog.Warn("begin pet drag", "error", callErr)
		return fmt.Errorf("GetCursorPos: %w", callErr)
	}
	var bounds rect
	ok, _, callErr = procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
	if ok == 0 {
		petDragActive.Store(false)
		slog.Warn("begin pet drag", "error", callErr)
		return fmt.Errorf("GetWindowRect: %w", callErr)
	}
	if !leftButtonDown() {
		petDragActive.Store(false)
		slog.Warn("begin pet drag", "reason", "left_button_released")
		return errors.New("left mouse button is no longer down")
	}

	slog.Info("pet drag started")
	go runPetDragLoop(hwnd, bounds, cursor)
	return nil
}

func runPetDragLoop(hwnd uintptr, startBounds rect, startCursor point) {
	defer func() {
		petDragActive.Store(false)
		slog.Info("pet drag ended")
	}()

	for leftButtonDown() {
		var cursor point
		ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
		if ok == 0 {
			return
		}
		x, y := calculateDragPosition(startBounds, startCursor, cursor)
		ok, _, _ = procSetWindowPos.Call(
			hwnd,
			0,
			uintptr(x),
			uintptr(y),
			0,
			0,
			swpNoSize|swpNoZOrder|swpNoActivate,
		)
		if ok == 0 {
			return
		}
		time.Sleep(8 * time.Millisecond)
	}
}

func leftButtonDown() bool {
	state, _, _ := procGetAsyncKeyState.Call(vkLeftButton)
	return uint16(state)&0x8000 != 0
}

func calculateDragPosition(startBounds rect, startCursor, currentCursor point) (int32, int32) {
	return startBounds.Left + currentCursor.X - startCursor.X,
		startBounds.Top + currentCursor.Y - startCursor.Y
}
