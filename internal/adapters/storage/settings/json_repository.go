package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"jarvis/internal/domain"
)

const settingsVersion = 1

type persistedSettings struct {
	Version  int                    `json:"version"`
	Provider domain.ProviderProfile `json:"provider"`
}

type JSONRepository struct {
	path string
	mu   sync.Mutex
}

func NewDefaultJSONRepository() (*JSONRepository, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("resolve user config directory: %w", err)
	}
	jarvisDir := filepath.Join(configDir, "Jarvis")
	if override := strings.TrimSpace(os.Getenv("JARVIS_CONFIG_DIR")); override != "" {
		jarvisDir = override
	}
	if err := os.MkdirAll(jarvisDir, 0o700); err != nil {
		return nil, fmt.Errorf("create Jarvis config directory: %w", err)
	}
	return NewJSONRepository(filepath.Join(jarvisDir, "settings.json")), nil
}

func NewJSONRepository(path string) *JSONRepository {
	return &JSONRepository{path: path}
}

func (r *JSONRepository) Load(ctx context.Context) (domain.ProviderProfile, bool, error) {
	if err := ctx.Err(); err != nil {
		return domain.ProviderProfile{}, false, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.ProviderProfile{}, false, nil
	}
	if err != nil {
		return domain.ProviderProfile{}, false, fmt.Errorf("read settings: %w", err)
	}

	var persisted persistedSettings
	if err := json.Unmarshal(data, &persisted); err != nil {
		return domain.ProviderProfile{}, false, fmt.Errorf("decode settings: %w", err)
	}
	if persisted.Version != settingsVersion {
		return domain.ProviderProfile{}, false, fmt.Errorf(
			"unsupported settings version %d",
			persisted.Version,
		)
	}
	if !persisted.Provider.IsConfigured() {
		return domain.ProviderProfile{}, false, nil
	}
	return persisted.Provider, true, nil
}

func (r *JSONRepository) Save(ctx context.Context, profile domain.ProviderProfile) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(r.path), 0o700); err != nil {
		return fmt.Errorf("create settings directory: %w", err)
	}
	data, err := json.MarshalIndent(persistedSettings{
		Version:  settingsVersion,
		Provider: profile,
	}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}

	temp, err := os.CreateTemp(filepath.Dir(r.path), ".settings-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary settings file: %w", err)
	}
	tempName := temp.Name()
	defer func() {
		_ = temp.Close()
		_ = os.Remove(tempName)
	}()

	if err := temp.Chmod(0o600); err != nil {
		return fmt.Errorf("secure temporary settings file: %w", err)
	}
	if _, err := temp.Write(data); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	if err := temp.Sync(); err != nil {
		return fmt.Errorf("sync settings: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close settings: %w", err)
	}
	if err := os.Rename(tempName, r.path); err != nil {
		return fmt.Errorf("replace settings: %w", err)
	}
	return nil
}
