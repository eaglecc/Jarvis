package bootstrap

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"

	"jarvis/internal/adapters/llm"
	locallog "jarvis/internal/adapters/logging"
	"jarvis/internal/adapters/secrets"
	settingsstorage "jarvis/internal/adapters/storage/settings"
	sqlitestorage "jarvis/internal/adapters/storage/sqlite"
	internalapp "jarvis/internal/application"
	platformwindows "jarvis/internal/platform/windows"
	transportwails "jarvis/internal/transport/wails"
)

func Run(assets fs.FS, appIcon []byte) (runErr error) {
	fileLogger, err := locallog.NewDefault()
	if err != nil {
		return fmt.Errorf("initialize local logging: %w", err)
	}
	logger := fileLogger.Logger()
	defer func() {
		if runErr != nil {
			logger.Error("application failed", "error", runErr)
		}
		_ = fileLogger.Close()
	}()

	slog.SetDefault(logger)
	logger.Info("application starting", "log_path", fileLogger.Path())

	var windowManager *platformwindows.Manager
	app := application.New(application.Options{
		Name:        "Jarvis",
		Description: "Windows desktop AI companion",
		Icon:        appIcon,
		Logger:      fileLogger.SystemLogger(),
		LogLevel:    slog.LevelWarn,
		ErrorHandler: func(err error) {
			logger.Error("Wails runtime error", "error", err)
		},
		PanicHandler: func(details *application.PanicDetails) {
			logger.Error(
				"Wails panic",
				"error", details.Error,
				"stack", details.StackTrace,
			)
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.jarvis.desktop",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if windowManager != nil {
					_ = windowManager.ShowChat()
				}
			},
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
	windowManager = platformwindows.NewManager(app, conversationRepository)
	if err := windowManager.CreateInitialWindows(); err != nil {
		_ = conversationRepository.Close()
		return err
	}
	_ = windowManager.CreateSystemTray(appIcon)
	app.OnShutdown(windowManager.FlushPetPosition)
	windowService := internalapp.NewWindowService(windowManager)
	linkService := internalapp.NewLinkService(platformwindows.ExternalLinkOpener{})

	app.RegisterService(application.NewService(transportwails.NewChatFacade(chatService)))
	app.RegisterService(application.NewService(transportwails.NewWindowFacade(windowService)))
	app.RegisterService(application.NewService(transportwails.NewSettingsFacade(settingsService)))
	app.RegisterService(application.NewService(transportwails.NewDiagnosticsFacade(logger)))
	app.RegisterService(application.NewService(transportwails.NewLinkFacade(linkService)))

	err = app.Run()
	chatService.Shutdown()
	closeErr := conversationRepository.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	logger.Info("application stopped")
	return err
}
