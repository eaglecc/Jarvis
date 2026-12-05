package ports

import (
	"context"

	"jarvis/internal/domain"
)

type SettingsRepository interface {
	Load(ctx context.Context) (domain.ProviderProfile, bool, error)
	Save(ctx context.Context, profile domain.ProviderProfile) error
}

type SecretStore interface {
	SaveAPIKey(profileID string, key string) error
	LoadAPIKey(profileID string) (string, error)
	HasAPIKey(profileID string) (bool, error)
	DeleteAPIKey(profileID string) error
}
