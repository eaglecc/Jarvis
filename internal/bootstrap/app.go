package bootstrap

import (
	"io/fs"

	"github.com/wailsapp/wails/v3/pkg/application"

	"jarvis/internal/adapters/llm/demo"
	internalapp "jarvis/internal/application"
	platformwindows "jarvis/internal/platform/windows"
	transportwails "jarvis/internal/transport/wails"
)

func Run(assets fs.FS) error {
	app := application.New(application.Options{
		Name:        "Jarvis",
		Description: "Windows desktop AI companion",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	events := transportwails.NewEventPublisher(app)
	chatService := internalapp.NewChatService(&demo.ChatProvider{}, events)
	windowManager := platformwindows.NewManager(app)
	if err := windowManager.CreateInitialWindows(); err != nil {
		return err
	}
	windowService := internalapp.NewWindowService(windowManager)

	app.RegisterService(application.NewService(transportwails.NewChatFacade(chatService)))
	app.RegisterService(application.NewService(transportwails.NewWindowFacade(windowService)))

	err := app.Run()
	chatService.Shutdown()
	return err
}
