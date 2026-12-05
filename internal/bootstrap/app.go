package bootstrap

import (
	"context"
	"io/fs"

	"github.com/wailsapp/wails/v3/pkg/application"

	"jarvis/internal/adapters/llm"
	"jarvis/internal/adapters/secrets"
	settingsstorage "jarvis/internal/adapters/storage/settings"
	sqlitestorage "jarvis/internal/adapters/storage/sqlite"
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
	settingsRepository, err := settingsstorage.NewDefaultJSONRepository()
	if err != nil {
		return err
	}
	settingsService := internalapp.NewSettingsService(
		settingsRepository,
		secrets.NewWinCredStore(),
		llm.NewProviderFactory(),
	)
	conversationRepository, err := sqlitestorage.OpenDefault()
	if err != nil {
		return err
	}
	conversation, err := conversationRepository.Initialize(context.Background())
	if err != nil {
		_ = conversationRepository.Close()
		return err
	}
	chatService := internalapp.NewChatService(
		conversation,
		settingsService,
		conversationRepository,
		events,
	)
	windowManager := platformwindows.NewManager(app)
	if err := windowManager.CreateInitialWindows(); err != nil {
		_ = conversationRepository.Close()
		return err
	}
	windowService := internalapp.NewWindowService(windowManager)

	app.RegisterService(application.NewService(transportwails.NewChatFacade(chatService)))
	app.RegisterService(application.NewService(transportwails.NewWindowFacade(windowService)))
	app.RegisterService(application.NewService(transportwails.NewSettingsFacade(settingsService)))

	err = app.Run()
	chatService.Shutdown()
	closeErr := conversationRepository.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return err
}
