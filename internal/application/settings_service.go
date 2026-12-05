package application

import (
	"context"
	"strings"
	"unicode/utf8"

	"jarvis/internal/domain"
	"jarvis/internal/ports"
)

type SettingsService struct {
	repository ports.SettingsRepository
	secrets    ports.SecretStore
	providers  ports.ChatProviderFactory
}

func NewSettingsService(
	repository ports.SettingsRepository,
	secrets ports.SecretStore,
	providers ports.ChatProviderFactory,
) *SettingsService {
	return &SettingsService{
		repository: repository,
		secrets:    secrets,
		providers:  providers,
	}
}

func (s *SettingsService) Get(ctx context.Context) (domain.SettingsSnapshot, error) {
	profile, found, err := s.repository.Load(ctx)
	if err != nil {
		return domain.SettingsSnapshot{}, domain.NewError(
			domain.CodeInternal,
			"读取模型设置失败",
			true,
			err,
		)
	}
	if !found {
		return domain.SettingsSnapshot{Profile: domain.ProviderProfile{
			ID: domain.DefaultProviderProfileID,
		}}, nil
	}

	hasAPIKey, err := s.secrets.HasAPIKey(profile.ID)
	if err != nil {
		return domain.SettingsSnapshot{}, domain.NewError(
			domain.CodeInternal,
			"读取 API Key 状态失败",
			true,
			err,
		)
	}

	return domain.SettingsSnapshot{
		Profile:    profile,
		HasAPIKey:  hasAPIKey,
		Configured: profile.IsConfigured() && (!domain.ProviderRequiresAPIKey(profile) || hasAPIKey),
	}, nil
}

func (s *SettingsService) SaveProvider(
	ctx context.Context,
	input domain.SaveProviderInput,
) (domain.SettingsSnapshot, error) {
	if input.ClearAPIKey && strings.TrimSpace(input.APIKey) != "" {
		return domain.SettingsSnapshot{}, domain.NewError(
			domain.CodeInvalidConfig,
			"不能同时保存和清除 API Key",
			false,
			nil,
		)
	}
	if utf8.RuneCountInString(input.APIKey) > 16_000 {
		return domain.SettingsSnapshot{}, domain.NewError(
			domain.CodeInvalidConfig,
			"API Key 过长",
			false,
			nil,
		)
	}

	profile, err := domain.NormalizeProviderProfile(domain.ProviderProfile{
		ID:      domain.DefaultProviderProfileID,
		BaseURL: input.BaseURL,
		Model:   input.Model,
	})
	if err != nil {
		return domain.SettingsSnapshot{}, err
	}

	if err := s.repository.Save(ctx, profile); err != nil {
		return domain.SettingsSnapshot{}, domain.NewError(
			domain.CodeInternal,
			"保存模型设置失败",
			true,
			err,
		)
	}

	apiKey := strings.TrimSpace(input.APIKey)
	switch {
	case input.ClearAPIKey:
		if err := s.secrets.DeleteAPIKey(profile.ID); err != nil {
			return domain.SettingsSnapshot{}, domain.NewError(
				domain.CodeInternal,
				"清除 API Key 失败",
				true,
				err,
			)
		}
	case apiKey != "":
		if err := s.secrets.SaveAPIKey(profile.ID, apiKey); err != nil {
			return domain.SettingsSnapshot{}, domain.NewError(
				domain.CodeInternal,
				"保存 API Key 失败",
				true,
				err,
			)
		}
	}

	return s.Get(ctx)
}

func (s *SettingsService) DeleteAPIKey(ctx context.Context) error {
	snapshot, err := s.Get(ctx)
	if err != nil {
		return err
	}
	if err := s.secrets.DeleteAPIKey(snapshot.Profile.ID); err != nil {
		return domain.NewError(domain.CodeInternal, "清除 API Key 失败", true, err)
	}
	return nil
}

func (s *SettingsService) ResolveChatProvider(ctx context.Context) (ports.ChatProvider, error) {
	profile, found, err := s.repository.Load(ctx)
	if err != nil {
		return nil, domain.NewError(domain.CodeInternal, "读取模型设置失败", true, err)
	}
	if !found || !profile.IsConfigured() {
		return nil, domain.NewError(
			domain.CodeNotConfigured,
			"还没有配置模型服务，请先打开设置",
			false,
			domain.ErrProviderProfileNotFound,
		)
	}

	normalized, err := domain.NormalizeProviderProfile(profile)
	if err != nil {
		return nil, err
	}
	hasAPIKey, err := s.secrets.HasAPIKey(normalized.ID)
	if err != nil {
		return nil, domain.NewError(domain.CodeInternal, "读取 API Key 状态失败", true, err)
	}
	if domain.ProviderRequiresAPIKey(normalized) && !hasAPIKey {
		return nil, domain.NewError(
			domain.CodeNotConfigured,
			"云模型服务缺少 API Key，请先打开设置",
			false,
			nil,
		)
	}

	apiKey := ""
	if hasAPIKey {
		apiKey, err = s.secrets.LoadAPIKey(normalized.ID)
		if err != nil {
			return nil, domain.NewError(domain.CodeInternal, "读取 API Key 失败", true, err)
		}
	}
	return s.providers.New(normalized, apiKey), nil
}
