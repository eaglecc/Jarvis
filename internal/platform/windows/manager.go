package windows

import (
	"errors"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	petWindowName      = "pet"
	chatWindowName     = "chat"
	settingsWindowName = "settings"
)

type Manager struct {
	app *application.App
	pet *application.WebviewWindow
}

func NewManager(app *application.App) *Manager {
	return &Manager{app: app}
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
		m.placePetBottomRight(window)
		if err := installPetHitTest(window); err != nil {
			fmt.Printf("install pet hit test: %v\n", err)
		}
	})
	m.pet = window
	return nil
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
