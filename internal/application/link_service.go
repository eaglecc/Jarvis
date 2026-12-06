package application

import (
	"jarvis/internal/domain"
	"jarvis/internal/ports"
)

type LinkService struct {
	opener ports.ExternalLinkOpener
}

func NewLinkService(opener ports.ExternalLinkOpener) *LinkService {
	return &LinkService{opener: opener}
}

func (s *LinkService) OpenExternalURL(value string) error {
	normalized, err := domain.NormalizeExternalURL(value)
	if err != nil {
		return err
	}
	if err := s.opener.OpenExternalURL(normalized); err != nil {
		return domain.NewError(domain.CodeInternal, "无法打开链接", true, err)
	}
	return nil
}
