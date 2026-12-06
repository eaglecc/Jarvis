package windows

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"jarvis/internal/domain"
	"jarvis/internal/ports"
)

const (
	petWindowName      = "pet"
	chatWindowName     = "chat"
	settingsWindowName = "settings"

	petPositionSaveDelay = 350 * time.Millisecond
)

type Manager struct {
	app        *application.App
	stateStore ports.WindowStateStore
	pet        *application.WebviewWindow

	mu               sync.Mutex
	positionTimer    *time.Timer
	userPetVisible   bool
	fullscreenHidden bool
	fullscreenOnce   sync.Once
}

func NewManager(app *application.App, stateStore ports.WindowStateStore) *Manager {
	return &Manager{
		app:            app,
		stateStore:     stateStore,
		userPetVisible: true,
	}
}

func (m *Manager) CreateInitialWindows() error {
	if err := m.createPetWindow(); err != nil {
		return err
	}
	showChatForDiagnostics := os.Getenv("JARVIS_SHOW_CHAT") == "1"
	if err := m.createChatWindow(!showChatForDiagnostics); err != nil {
		return err
	}
	if err := m.createSettingsWindow(true); err != nil {
		return err
	}
	return nil
}

func (m *Manager) ShowChat() error {
	if window, ok := m.app.Window.GetByName(chatWindowName); ok {
		window.Show()
		window.Focus()
		return nil
	}
	return m.createChatWindow(false)
}

func (m *Manager) ShowSettings() error {
	if window, ok := m.app.Window.GetByName(settingsWindowName); ok {
		window.Show()
		window.Focus()
		return nil
	}
	return m.createSettingsWindow(false)
}

func (m *Manager) BeginPetDrag() error {
	if _, err := m.PetWindow(); err != nil {
		return err
	}
	return beginPetDrag(petWindowHandle)
}

func (m *Manager) ShowPet() error {
	window, err := m.PetWindow()
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.userPetVisible = true
	shouldShow := !m.fullscreenHidden
	m.mu.Unlock()
	if shouldShow {
		window.Show()
		window.Focus()
	}
	return nil
}

func (m *Manager) TogglePet() error {
	window, err := m.PetWindow()
	if err != nil {
		return err
	}
	if window.IsVisible() {
		m.mu.Lock()
		m.userPetVisible = false
		m.mu.Unlock()
		window.Hide()
		return nil
	}
	return m.ShowPet()
}

func (m *Manager) FlushPetPosition() {
	m.mu.Lock()
	if m.positionTimer != nil {
		m.positionTimer.Stop()
		m.positionTimer = nil
	}
	m.mu.Unlock()
	m.savePetPosition()
}

func (m *Manager) createPetWindow() error {
	if _, ok := m.app.Window.GetByName(petWindowName); ok {
		return nil
	}

	showInTaskbarForDiagnostics := os.Getenv("JARVIS_SHOW_PET_IN_TASKBAR") == "1"
	window := m.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             petWindowName,
		Title:            "Jarvis",
		URL:              "/pet.html",
		Width:            280,
		Height:           320,
		MinWidth:         280,
		MinHeight:        320,
		MaxWidth:         280,
		MaxHeight:        320,
		Frameless:        true,
		DisableResize:    true,
		AlwaysOnTop:      true,
		BackgroundType:   application.BackgroundTypeTransparent,
		BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		DevToolsEnabled:  false,
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionMicrophone:    application.PermissionDeny,
			application.PermissionCamera:        application.PermissionDeny,
			application.PermissionGeolocation:   application.PermissionDeny,
			application.PermissionNotifications: application.PermissionDeny,
			application.PermissionClipboardRead: application.PermissionDeny,
		},
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   !showInTaskbarForDiagnostics,
			DisableFramelessWindowDecorations: true,
		},
	})

	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		m.restorePetPosition(window)
		if err := installPetHitTest(window); err != nil {
			fmt.Printf("install pet hit test: %v\n", err)
		}
		if os.Getenv("JARVIS_DISABLE_FULLSCREEN_HIDE") != "1" {
			m.fullscreenOnce.Do(func() {
				startFullscreenWatcher(func(hidden bool) {
					m.setFullscreenHidden(hidden)
				})
			})
		}
	})
	window.OnWindowEvent(events.Common.WindowDidMove, func(*application.WindowEvent) {
		m.schedulePetPositionSave()
	})
	m.pet = window
	return nil
}

func (m *Manager) restorePetPosition(window *application.WebviewWindow) {
	if m.stateStore != nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		position, ok, err := m.stateStore.LoadWindowPosition(ctx)
		cancel()
		if err == nil && ok {
			screen := m.app.Screen.GetByID(position.ScreenID)
			if screen == nil {
				screen = m.app.Screen.ScreenNearestDipPoint(application.Point{
					X: position.X,
					Y: position.Y,
				})
			}
			if screen != nil {
				window.SetPosition(
					clamp(position.X, screen.WorkArea.X, screen.WorkArea.X+screen.WorkArea.Width-280),
					clamp(position.Y, screen.WorkArea.Y, screen.WorkArea.Y+screen.WorkArea.Height-320),
				)
				return
			}
		}
	}
	m.placePetBottomRight(window)
}

func (m *Manager) placePetBottomRight(window *application.WebviewWindow) {
	screen := m.app.Screen.GetPrimary()
	if screen == nil {
		return
	}

	const width = 280
	const height = 320
	const margin = 24
	x := screen.WorkArea.X + screen.WorkArea.Width - width - margin
	y := screen.WorkArea.Y + screen.WorkArea.Height - height - margin
	window.SetPosition(x, y)
}

func (m *Manager) schedulePetPositionSave() {
	m.mu.Lock()
	if m.positionTimer != nil {
		m.positionTimer.Stop()
	}
	m.positionTimer = time.AfterFunc(petPositionSaveDelay, m.savePetPosition)
	m.mu.Unlock()
}

func (m *Manager) savePetPosition() {
	if m.pet == nil || m.stateStore == nil {
		return
	}
	screen, err := m.pet.GetScreen()
	if err != nil || screen == nil {
		return
	}
	x, y := m.pet.Position()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := m.stateStore.SaveWindowPosition(ctx, domain.WindowPosition{
		ScreenID: screen.ID,
		X:        x,
		Y:        y,
	}); err != nil {
		fmt.Printf("save pet window position: %v\n", err)
	}
}

func (m *Manager) setFullscreenHidden(hidden bool) {
	window, err := m.PetWindow()
	if err != nil {
		return
	}
	m.mu.Lock()
	if m.fullscreenHidden == hidden {
		m.mu.Unlock()
		return
	}
	m.fullscreenHidden = hidden
	userVisible := m.userPetVisible
	m.mu.Unlock()

	if hidden {
		window.Hide()
	} else if userVisible {
		window.Show()
	}
}

func (m *Manager) createChatWindow(hidden bool) error {
	window := m.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             chatWindowName,
		Title:            "Jarvis · 对话",
		URL:              "/chat.html",
		Width:            560,
		Height:           760,
		MinWidth:         460,
		MinHeight:        560,
		Hidden:           hidden,
		BackgroundColour: application.NewRGB(243, 238, 229),
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionMicrophone: application.PermissionDeny,
			application.PermissionCamera:     application.PermissionDeny,
		},
	})
	window.Center()
	if !hidden {
		window.Show()
		window.Focus()
	}
	return nil
}

func (m *Manager) createSettingsWindow(hidden bool) error {
	window := m.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             settingsWindowName,
		Title:            "Jarvis · 设置",
		URL:              "/settings.html",
		Width:            900,
		Height:           680,
		MinWidth:         720,
		MinHeight:        560,
		Hidden:           hidden,
		BackgroundColour: application.NewRGB(243, 238, 229),
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionMicrophone: application.PermissionDeny,
			application.PermissionCamera:     application.PermissionDeny,
		},
	})
	window.Center()
	if !hidden {
		window.Show()
		window.Focus()
	}
	return nil
}

var errPetWindowUnavailable = errors.New("pet window is unavailable")

func (m *Manager) PetWindow() (*application.WebviewWindow, error) {
	if m.pet == nil {
		return nil, errPetWindowUnavailable
	}
	return m.pet, nil
}

func clamp(value, minimum, maximum int) int {
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}
