//go:build windows

package windows

import (
	"fmt"

	"golang.org/x/sys/windows"

	"jarvis/internal/domain"
)

type ExternalLinkOpener struct{}

func (ExternalLinkOpener) OpenExternalURL(value string) error {
	normalized, err := domain.NormalizeExternalURL(value)
	if err != nil {
		return err
	}
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return fmt.Errorf("encode shell verb: %w", err)
	}
	target, err := windows.UTF16PtrFromString(normalized)
	if err != nil {
		return fmt.Errorf("encode external URL: %w", err)
	}
	if err := windows.ShellExecute(0, verb, target, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("open external URL: %w", err)
	}
	return nil
}
