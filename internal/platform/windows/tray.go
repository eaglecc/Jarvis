package windows

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (m *Manager) CreateSystemTray(icon []byte) *application.SystemTray {
	autoStartEnabled, err := m.app.Autostart.IsEnabled()
	if err != nil {
		log.Printf("read autostart status: %v", err)
	}

	menu := application.NewMenu()
	menu.Add("显示 / 隐藏 Jarvis").OnClick(func(*application.Context) {
		if err := m.TogglePet(); err != nil {
			log.Printf("toggle pet: %v", err)
		}
	})
	menu.Add("打开聊天").OnClick(func(*application.Context) {
		if err := m.ShowChat(); err != nil {
			log.Printf("open chat: %v", err)
		}
	})
	menu.Add("设置").OnClick(func(*application.Context) {
		if err := m.ShowSettings(); err != nil {
			log.Printf("open settings: %v", err)
		}
	})
	menu.AddSeparator()

	autoStartItem := menu.AddCheckbox("开机启动", autoStartEnabled)
	autoStartItem.OnClick(func(*application.Context) {
		var toggleErr error
		if autoStartItem.Checked() {
			toggleErr = m.app.Autostart.Enable()
		} else {
			toggleErr = m.app.Autostart.Disable()
		}
		if toggleErr != nil {
			autoStartItem.SetChecked(!autoStartItem.Checked())
			log.Printf("update autostart: %v", toggleErr)
		}
	})

	menu.AddSeparator()
	menu.Add("退出 Jarvis").OnClick(func(*application.Context) {
		m.FlushPetPosition()
		m.app.Quit()
	})

	tray := m.app.SystemTray.New()
	if len(icon) > 0 {
		tray.SetIcon(icon)
	}
	tray.SetTooltip("Jarvis")
	tray.SetMenu(menu)
	tray.OnClick(func() {
		if err := m.TogglePet(); err != nil {
			log.Printf("toggle pet from tray: %v", err)
		}
	})
	return tray
}
