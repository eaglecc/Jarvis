package secrets

import (
	"errors"
	"fmt"

	"github.com/danieljoos/wincred"
)

var ErrNotFound = errors.New("secret not found")

type WinCredStore struct{}

func NewWinCredStore() *WinCredStore {
	return &WinCredStore{}
}

func (s *WinCredStore) SaveAPIKey(profileID string, key string) error {
	credential := wincred.NewGenericCredential(targetName(profileID))
	credential.UserName = "Jarvis"
	credential.Comment = "Jarvis model provider API key"
	credential.CredentialBlob = []byte(key)
	if err := credential.Write(); err != nil {
		return fmt.Errorf("write Windows credential: %w", err)
	}
	return nil
}

func (s *WinCredStore) LoadAPIKey(profileID string) (string, error) {
	credential, err := wincred.GetGenericCredential(targetName(profileID))
	if errors.Is(err, wincred.ErrElementNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("read Windows credential: %w", err)
	}
	return string(credential.CredentialBlob), nil
}

func (s *WinCredStore) HasAPIKey(profileID string) (bool, error) {
	_, err := s.LoadAPIKey(profileID)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *WinCredStore) DeleteAPIKey(profileID string) error {
	credential, err := wincred.GetGenericCredential(targetName(profileID))
	if errors.Is(err, wincred.ErrElementNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find Windows credential: %w", err)
	}
	if err := credential.Delete(); err != nil && !errors.Is(err, wincred.ErrElementNotFound) {
		return fmt.Errorf("delete Windows credential: %w", err)
	}
	return nil
}

func targetName(profileID string) string {
	return "Jarvis/provider/" + profileID + "/api-key"
}
